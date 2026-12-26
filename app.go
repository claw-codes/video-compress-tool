package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx     context.Context
	initial []string

	once    sync.Once
	mu      sync.Mutex
	ffmpeg  string
	problem string
	videos  map[string]Video
	nextID  int
	tmpDir  string

	bg       context.Context // 做对比片段用，关窗口时一起停
	bgCancel context.CancelFunc
	clips    map[string]*clip // 片段文件名 -> 做好了没有
	sem      chan struct{}    // 同时最多做两个片段

	running   bool
	runCancel context.CancelFunc
	jobs      []*Job
}

// Job 是压缩队列里的一个视频。
type Job struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Size     int64   `json:"size"`
	Seconds  float64 `json:"seconds"`
	Copy     bool    `json:"copy"`   // 本来就够小，原样放一份
	Status   string  `json:"status"` // wait / run / ok / fail
	Progress float64 `json:"progress"`
	OutName  string  `json:"outName"`
	OutPath  string  `json:"outPath"`
	OutSize  int64   `json:"outSize"`
	Error    string  `json:"error"`
}

func NewApp(args []string) *App {
	bg, cancel := context.WithCancel(context.Background())
	return &App{initial: args, videos: map[string]Video{}, clips: map[string]*clip{}, sem: make(chan struct{}, 2), bg: bg, bgCancel: cancel}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// prepare 找到（Windows 上是释放出）ffmpeg，并确认它能跑。
func (a *App) prepare() {
	path, err := locateFfmpeg()
	if err == nil {
		cmd := exec.Command(path, "-version")
		quiet(cmd)
		err = cmd.Run()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil {
		a.problem = ffmpegProblem(err)
		return
	}
	a.ffmpeg = path
	a.tmpDir, _ = os.MkdirTemp("", "video-compress-")
}

func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	if a.runCancel != nil {
		a.runCancel()
	}
	a.bgCancel()
	tmp := a.tmpDir
	a.mu.Unlock()
	if tmp != "" {
		time.Sleep(150 * time.Millisecond)
		os.RemoveAll(tmp)
	}
}

func (a *App) beforeClose(ctx context.Context) bool {
	a.mu.Lock()
	running := a.running
	a.mu.Unlock()
	if !running {
		return false
	}
	return !a.confirm("还在压缩", "现在关掉，正在压的这个视频不会保存。确定要关掉吗？", "关掉", "继续压缩")
}

// confirm 弹一个系统的确认框。
func (a *App) confirm(title, message, yes, no string) bool {
	opts := wr.MessageDialogOptions{Type: wr.QuestionDialog, Title: title, Message: message}
	if runtime.GOOS == "windows" {
		opts.DefaultButton = "No"
		res, _ := wr.MessageDialog(a.ctx, opts)
		return res == "Yes"
	}
	opts.Buttons = []string{yes, no}
	opts.DefaultButton = no
	opts.CancelButton = no
	res, _ := wr.MessageDialog(a.ctx, opts)
	return res == yes
}

// ---------- 给界面调用的 ----------

type ReadyInfo struct {
	Problem string  `json:"problem"`
	Videos  []Video `json:"videos"`
}

// Ready 界面加载好之后调用：工具能不能用，以及启动时带进来的视频（把视频拖到图标上打开）。
func (a *App) Ready() ReadyInfo {
	a.once.Do(a.prepare)
	a.mu.Lock()
	problem := a.problem
	a.mu.Unlock()
	if problem != "" {
		return ReadyInfo{Problem: problem}
	}
	res := a.AddPaths(a.initial)
	a.initial = nil
	return ReadyInfo{Videos: res.Videos}
}

type AddResult struct {
	Videos  []Video `json:"videos"`
	Skipped int     `json:"skipped"`
}

// PickFiles 弹出系统的选文件窗口。
func (a *App) PickFiles() AddResult {
	paths, err := wr.OpenMultipleFilesDialog(a.ctx, wr.OpenDialogOptions{
		Title: "选择视频",
		Filters: []wr.FileFilter{{
			DisplayName: "视频文件",
			Pattern:     "*.mp4;*.mov;*.m4v;*.mkv;*.avi;*.flv;*.wmv;*.webm;*.ts;*.mts;*.m2ts;*.mpg;*.mpeg;*.3gp",
		}},
	})
	if err != nil || len(paths) == 0 {
		return AddResult{Videos: []Video{}}
	}
	return a.AddPaths(paths)
}

// AddPaths 读取这些文件的信息（拖进来的也走这里）。不是视频的直接跳过。
func (a *App) AddPaths(paths []string) AddResult {
	res := AddResult{Videos: []Video{}}
	a.once.Do(a.prepare)
	a.mu.Lock()
	ffmpeg := a.ffmpeg
	a.mu.Unlock()
	if ffmpeg == "" {
		return res
	}
	type entry struct{ path, root string }
	var list []entry
	for _, p := range paths {
		st, err := os.Stat(p)
		switch {
		case err != nil:
			res.Skipped++
		case st.IsDir():
			// 整个文件夹：里面（含子文件夹）的视频都要，别的文件不管
			for _, f := range scanFolder(p) {
				list = append(list, entry{f, p})
			}
		case videoExts[strings.ToLower(filepath.Ext(p))]:
			list = append(list, entry{p, ""})
		default:
			res.Skipped++
		}
	}
	for _, e := range list {
		p := e.path
		v := probe(ffmpeg, p)
		v.Root = e.root
		a.mu.Lock()
		a.nextID++
		v.ID = fmt.Sprintf("v%d", a.nextID)
		a.videos[v.ID] = v
		a.mu.Unlock()
		res.Videos = append(res.Videos, v)
	}
	return res
}

// ChooseDir 让用户另选一个保存的文件夹。没选返回空。
func (a *App) ChooseDir() string {
	dir, err := wr.OpenDirectoryDialog(a.ctx, wr.OpenDialogOptions{Title: "选择保存到哪个文件夹", CanCreateDirectories: true})
	if err != nil {
		return ""
	}
	return dir
}

type PreviewResult struct {
	Src    string  `json:"src"`
	Out    string  `json:"out"`
	Length float64 `json:"length"`
	Bytes  int64   `json:"bytes"`
}

type clip struct {
	done chan struct{}
	err  error
}

// makeClip 做一个对比片段。同一个片段只做一次；有人正在做就等它做完。
func (a *App) makeClip(ffmpeg, tmp, name string, args []string) error {
	a.mu.Lock()
	if c, ok := a.clips[name]; ok {
		a.mu.Unlock()
		<-c.done
		return c.err
	}
	c := &clip{done: make(chan struct{})}
	a.clips[name] = c
	ctx := a.bg
	a.mu.Unlock()

	a.sem <- struct{}{}
	part := filepath.Join(tmp, name+".part")
	c.err = runFfmpeg(ctx, ffmpeg, append(append([]string{}, args...), part), 0, nil)
	if c.err == nil {
		c.err = os.Rename(part, filepath.Join(tmp, name))
	} else {
		os.Remove(part)
	}
	<-a.sem
	if c.err != nil {
		a.mu.Lock()
		delete(a.clips, name)
		a.mu.Unlock()
	}
	close(c.done)
	return c.err
}

// Preview 截取视频里的几秒钟，做出左右两段对比片段。做过的直接返回，所以界面可以提前把三档都要一遍。
func (a *App) Preview(id, tierKey string) (PreviewResult, error) {
	a.once.Do(a.prepare)
	a.mu.Lock()
	v, ok := a.videos[id]
	t, okTier := tiers[tierKey]
	ffmpeg, tmp := a.ffmpeg, a.tmpDir
	a.mu.Unlock()
	if !ok || !okTier || v.Problem != "" || ffmpeg == "" {
		return PreviewResult{}, errors.New("没有可以对比的视频")
	}

	length := previewSecs
	if v.Seconds < length {
		length = v.Seconds
	}
	start := v.Seconds * 0.35
	if start > v.Seconds-length {
		start = v.Seconds - length
	}
	if start < 0 {
		start = 0
	}
	cut := []string{"-ss", fmt.Sprintf("%.3f", start), "-t", fmt.Sprintf("%.3f", length), "-i", v.Path}
	srcName := id + "-src.mp4"
	outName := fmt.Sprintf("%s-%s.mp4", id, t.Key)

	var wg sync.WaitGroup
	var errSrc, errOut error
	wg.Add(2)
	go func() {
		defer wg.Done()
		errSrc = a.makeClip(ffmpeg, tmp, srcName, append(append([]string{}, cut...), sourceClipArgs(v)...))
	}()
	go func() {
		defer wg.Done()
		errOut = a.makeClip(ffmpeg, tmp, outName, append(append([]string{}, cut...), encodeArgs(v, t, false)...))
	}()
	wg.Wait()
	if errSrc != nil {
		return PreviewResult{}, errSrc
	}
	if errOut != nil {
		return PreviewResult{}, errOut
	}
	var bytes int64
	if st, err := os.Stat(filepath.Join(tmp, outName)); err == nil {
		bytes = st.Size()
	}
	return PreviewResult{Src: "/clip/" + srcName, Out: "/clip/" + outName, Length: length, Bytes: bytes}, nil
}

// clipHandler 把对比片段送给界面播放。
func (a *App) clipHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/clip/") {
			http.NotFound(w, r)
			return
		}
		name := filepath.Base(r.URL.Path)
		a.mu.Lock()
		tmp := a.tmpDir
		a.mu.Unlock()
		if tmp == "" || !strings.HasSuffix(name, ".mp4") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, filepath.Join(tmp, name))
	})
}

type RunState struct {
	Jobs     []Job `json:"jobs"`
	Finished bool  `json:"finished"`
	Canceled bool  `json:"canceled"`
}

func (a *App) snapshot(finished, canceled bool) RunState {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := RunState{Finished: finished, Canceled: canceled, Jobs: make([]Job, len(a.jobs))}
	for i, j := range a.jobs {
		s.Jobs[i] = *j
	}
	return s
}

// Start 开始处理这些视频：copyIds 里的本来就够小，原样放一份；其余的压缩。
// outDir 为空表示放在原视频旁边的「压缩后」文件夹。进度通过 "run" 事件发给界面。
func (a *App) Start(tierKey string, ids []string, copyIds []string, outDir string) error {
	t, ok := tiers[tierKey]
	if !ok {
		return errors.New("没有这个清晰度")
	}
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		return errors.New("正在压缩中")
	}
	asIs := map[string]bool{}
	for _, id := range copyIds {
		asIs[id] = true
	}
	var list []Video
	a.jobs = nil
	for _, id := range ids {
		if v, ok := a.videos[id]; ok && v.Problem == "" {
			list = append(list, v)
			job := &Job{ID: v.ID, Name: v.Name, Size: v.Size, Seconds: v.Seconds, Copy: asIs[id], Status: "wait"}
			if job.Copy {
				job.Seconds = 1 // 复制很快，进度条里只占一点点
			}
			a.jobs = append(a.jobs, job)
		}
	}
	if len(list) == 0 {
		a.mu.Unlock()
		return errors.New("没有要压缩的视频")
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.running, a.runCancel = true, cancel
	ffmpeg, jobs := a.ffmpeg, a.jobs
	a.mu.Unlock()

	go func() {
		awake := keepAwake()
		stop := make(chan struct{})
		go func() {
			tick := time.NewTicker(400 * time.Millisecond)
			defer tick.Stop()
			for {
				select {
				case <-stop:
					return
				case <-tick.C:
					wr.EventsEmit(a.ctx, "run", a.snapshot(false, false))
				}
			}
		}()

		canceled := false
		for i, v := range list {
			if ctx.Err() != nil {
				canceled = true
				break
			}
			job := jobs[i]
			a.mu.Lock()
			job.Status = "run"
			a.mu.Unlock()
			dir := destDir(v, outDir)
			var path string
			var size int64
			var err error
			if job.Copy {
				path, size, err = copyAsIs(v, dir)
			} else {
				path, size, err = compress(ctx, ffmpeg, v, t, dir, func(p float64) {
					a.mu.Lock()
					job.Progress = p
					a.mu.Unlock()
				})
			}
			a.mu.Lock()
			switch {
			case err == errCanceled:
				job.Status, job.Progress = "wait", 0
				canceled = true
			case err != nil:
				job.Status, job.Error = "fail", err.Error()
			default:
				job.Status, job.Progress = "ok", 1
				job.OutPath, job.OutName, job.OutSize = path, filepath.Base(path), size
			}
			a.mu.Unlock()
			if canceled {
				break
			}
		}
		close(stop)
		awake()
		a.mu.Lock()
		a.running, a.runCancel = false, nil
		a.mu.Unlock()
		wr.EventsEmit(a.ctx, "run", a.snapshot(true, canceled))
	}()
	return nil
}

// CancelRun 先问一句，确定了才停。
func (a *App) CancelRun() bool {
	a.mu.Lock()
	running := a.running
	a.mu.Unlock()
	if !running {
		return false
	}
	if !a.confirm("取消压缩", "确定要取消吗？正在压的这个视频不会保存，已经压好的会留着。", "取消压缩", "继续压缩") {
		return false
	}
	a.mu.Lock()
	if a.runCancel != nil {
		a.runCancel()
	}
	a.mu.Unlock()
	return true
}

// Reveal 打开文件所在的文件夹，并选中这个文件。
func (a *App) Reveal(path string) {
	if _, err := os.Stat(path); err != nil {
		return
	}
	reveal(path)
}

// ---------- 自测 ----------

func selfTest(args []string) int {
	if len(args) < 4 {
		return 2
	}
	input, tierKey, outDir, resultFile := args[0], args[1], args[2], args[3]
	result := map[string]interface{}{}
	write := func(code int) int {
		b, _ := json.MarshalIndent(result, "", "  ")
		os.WriteFile(resultFile, b, 0644)
		return code
	}
	ffmpeg, err := locateFfmpeg()
	if err != nil {
		result["error"] = ffmpegProblem(err)
		return write(1)
	}
	result["ffmpeg"] = ffmpeg
	v := probe(ffmpeg, input)
	result["video"] = v
	if v.Problem != "" {
		return write(1)
	}
	started := time.Now()
	last := 0.0
	path, size, err := compress(context.Background(), ffmpeg, v, tiers[tierKey], outDir, func(p float64) { last = p })
	result["seconds"] = time.Since(started).Seconds()
	result["lastProgress"] = last
	if err != nil {
		result["error"] = err.Error()
		return write(1)
	}
	result["outPath"], result["outSize"] = path, size
	result["out"] = probe(ffmpeg, path)
	return write(0)
}

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Video 是一个被选中的视频的基本信息。Problem 不为空表示压不了。
type Video struct {
	ID      string  `json:"id"`
	Path    string  `json:"path"`
	Name    string  `json:"name"`
	Size    int64   `json:"size"`
	Seconds float64 `json:"seconds"`
	Width   int     `json:"width"`
	Height  int     `json:"height"`
	Fps     float64 `json:"fps"`
	Kbps    int     `json:"kbps"`
	Problem string  `json:"problem"`
	Root    string  `json:"root"` // 是从哪个拖进来的文件夹里找到的；单独拖进来的为空
}

// Tier 是一档清晰度：画面短边最多多少、画质系数、码率上限。
// 用「画质系数 + 码率上限」而不是固定码率：画面简单的课（比如幻灯片）会自动压得更小。
type Tier struct {
	Key       string
	ShortSide int
	Crf       int
	Kbps      int
}

var tiers = map[string]Tier{
	"high": {Key: "high", ShortSide: 1080, Crf: 22, Kbps: 3000},
	"mid":  {Key: "mid", ShortSide: 720, Crf: 23, Kbps: 2000},
	"low":  {Key: "low", ShortSide: 720, Crf: 26, Kbps: 1200},
}

const (
	audioKbps   = 128
	x264Preset  = "veryfast"
	previewSecs = 6.0
)

var videoExts = map[string]bool{
	".mp4": true, ".mov": true, ".m4v": true, ".mkv": true, ".avi": true, ".flv": true, ".wmv": true,
	".webm": true, ".ts": true, ".mts": true, ".m2ts": true, ".mpg": true, ".mpeg": true, ".3gp": true,
}

var (
	reDuration = regexp.MustCompile(`Duration: (\d+):(\d+):(\d+(?:\.\d+)?)`)
	reSize     = regexp.MustCompile(`, (\d{2,5})x(\d{2,5})[\s,\[]`)
	reFps      = regexp.MustCompile(`([\d.]+) fps`)
	reTbr      = regexp.MustCompile(`([\d.]+) tbr`)
	reRotNew   = regexp.MustCompile(`rotation of (-?[\d.]+) degrees`)
	reRotOld   = regexp.MustCompile(`(?m)^\s*rotate\s*:\s*(-?\d+)`)
)

// probe 读视频的时长、画面大小、帧率。靠解析 ffmpeg -i 的输出，不用另带 ffprobe。
func probe(ffmpeg, path string) Video {
	v := Video{Path: path, Name: filepath.Base(path)}
	st, err := os.Stat(path)
	if err != nil || st.IsDir() {
		v.Problem = "找不到这个文件"
		return v
	}
	v.Size = st.Size()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-i", path)
	quiet(cmd)
	var out bytes.Buffer
	cmd.Stderr = &out
	_ = cmd.Run() // 没给输出文件，退出码一定非 0，属正常
	text := out.String()

	var videoLine string
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "Stream #") && strings.Contains(line, "Video:") && !strings.Contains(line, "attached pic") {
			videoLine = line
			break
		}
	}
	if videoLine == "" {
		if strings.Contains(text, "Audio:") {
			v.Problem = "这个文件里只有声音，没有画面"
		} else {
			v.Problem = "读不出这个视频，可能不是视频文件，或者文件不完整"
		}
		return v
	}
	if m := reSize.FindStringSubmatch(videoLine); m != nil {
		v.Width, _ = strconv.Atoi(m[1])
		v.Height, _ = strconv.Atoi(m[2])
	}
	if m := reFps.FindStringSubmatch(videoLine); m != nil {
		v.Fps, _ = strconv.ParseFloat(m[1], 64)
	} else if m := reTbr.FindStringSubmatch(videoLine); m != nil {
		v.Fps, _ = strconv.ParseFloat(m[1], 64)
	}
	if m := reDuration.FindStringSubmatch(text); m != nil {
		h, _ := strconv.ParseFloat(m[1], 64)
		mi, _ := strconv.ParseFloat(m[2], 64)
		s, _ := strconv.ParseFloat(m[3], 64)
		v.Seconds = h*3600 + mi*60 + s
	}
	// 手机竖着录的视频：存的是横的，播放时再转过来
	rot := 0.0
	if m := reRotNew.FindStringSubmatch(text); m != nil {
		rot, _ = strconv.ParseFloat(m[1], 64)
	} else if m := reRotOld.FindStringSubmatch(text); m != nil {
		rot, _ = strconv.ParseFloat(m[1], 64)
	}
	if r := int(rot+360*4+0.5) % 180; r == 90 {
		v.Width, v.Height = v.Height, v.Width
	}
	if v.Seconds <= 0 || v.Width == 0 || v.Height == 0 {
		v.Problem = "读不出这个视频的时长或画面大小"
		return v
	}
	v.Kbps = int(float64(v.Size) * 8 / v.Seconds / 1000)
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// videoFilter 拼出画面处理：60 帧降到 30 帧、超过这一档的缩小、宽高取偶数。
func videoFilter(v Video, shortSide int) string {
	var f []string
	if v.Fps > 33 {
		if v.Fps > 49 && v.Fps < 51 {
			f = append(f, "fps=25")
		} else {
			f = append(f, "fps=30")
		}
	}
	if minInt(v.Width, v.Height) > shortSide {
		s := strconv.Itoa(shortSide)
		f = append(f, "scale='if(gt(iw,ih),-2,"+s+")':'if(gt(iw,ih),"+s+",-2)':flags=lanczos")
	} else {
		f = append(f, "scale=trunc(iw/2)*2:trunc(ih/2)*2")
	}
	f = append(f, "format=yuv420p")
	return strings.Join(f, ",")
}

// encodeArgs 是正式压缩（以及右侧对比片段）用的参数，两处必须一致，对比才算数。
func encodeArgs(v Video, t Tier, withAudio bool) []string {
	args := []string{
		"-map", "0:v:0",
		"-vf", videoFilter(v, t.ShortSide),
		"-c:v", "libx264", "-preset", x264Preset, "-profile:v", "high",
		"-crf", strconv.Itoa(t.Crf),
		"-maxrate", fmt.Sprintf("%dk", t.Kbps), "-bufsize", fmt.Sprintf("%dk", t.Kbps*2),
		"-force_key_frames", "expr:gte(t,n_forced*2)", // 两秒一个关键帧，学员拖进度条跟手
	}
	if withAudio {
		args = append(args, "-map", "0:a:0?", "-c:a", "aac", "-b:a", fmt.Sprintf("%dk", audioKbps), "-ac", "2")
	} else {
		args = append(args, "-an")
	}
	return append(args, "-sn", "-dn", "-map_metadata", "-1", "-map_chapters", "-1",
		"-movflags", "+faststart", "-f", "mp4") // 索引放文件开头，学员点开就能播
}

// sourceClipArgs 是左侧「原视频」对比片段的参数：几乎无损，只为了让窗口里放得出来（H.265 等也能看）。
func sourceClipArgs(v Video) []string {
	return []string{
		"-map", "0:v:0", "-an",
		"-vf", videoFilter(Video{Width: v.Width, Height: v.Height, Fps: v.Fps}, 2160),
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "12",
		"-force_key_frames", "expr:gte(t,n_forced*1)",
		"-sn", "-dn", "-movflags", "+faststart", "-f", "mp4",
	}
}

// runFfmpeg 跑一次 ffmpeg。total 是要处理的秒数，用来算进度。
func runFfmpeg(ctx context.Context, ffmpeg string, args []string, total float64, onProgress func(float64)) error {
	full := append([]string{"-hide_banner", "-nostdin", "-loglevel", "error", "-nostats", "-progress", "pipe:1", "-y"}, args...)
	cmd := exec.CommandContext(ctx, ffmpeg, full...)
	background(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	lowerPriority(cmd)
	sc := bufio.NewScanner(stdout)
	for sc.Scan() {
		line := sc.Text()
		if onProgress == nil || total <= 0 {
			continue
		}
		// 老版本的 out_time_ms 其实也是微秒
		for _, key := range []string{"out_time_us=", "out_time_ms="} {
			if strings.HasPrefix(line, key) {
				if us, err := strconv.ParseFloat(strings.TrimPrefix(line, key), 64); err == nil && us >= 0 {
					p := us / 1e6 / total
					if p > 1 {
						p = 1
					}
					onProgress(p)
				}
				break
			}
		}
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return errCanceled
	}
	if err != nil {
		return errors.New(explain(stderr.String()))
	}
	return nil
}

var errCanceled = errors.New("已取消")

// explain 把 ffmpeg 的英文报错换成看得懂的话。
func explain(stderr string) string {
	low := strings.ToLower(stderr)
	switch {
	case strings.Contains(low, "no space left"):
		return "硬盘满了，存不下"
	case strings.Contains(low, "permission denied"), strings.Contains(low, "access is denied"):
		return "这个位置不让保存，请换一个保存位置"
	case strings.Contains(low, "invalid data found"), strings.Contains(low, "moov atom not found"):
		return "这个视频文件不完整或已损坏"
	case strings.Contains(low, "decoder") && strings.Contains(low, "not found"):
		return "这种视频编码处理不了"
	}
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if len(last) > 120 {
		last = last[:120]
	}
	if last == "" {
		return "压缩中途出错"
	}
	return "压缩中途出错：" + last
}

// freshName 在文件夹里取一个不重名的文件名：已有同名的就加 (2)、(3)。
func freshName(dir, base string) string {
	for n := 1; n < 1000; n++ {
		name := base + ".mp4"
		if n > 1 {
			name = fmt.Sprintf("%s (%d).mp4", base, n)
		}
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			if _, err := os.Stat(filepath.Join(dir, name+".part")); os.IsNotExist(err) {
				return name
			}
		}
	}
	return fmt.Sprintf("%s-%d.mp4", base, time.Now().Unix())
}

// compress 把一个视频压成指定档位，存到 dir 里。先写成 .part，成功后才改成正式名字。
func compress(ctx context.Context, ffmpeg string, v Video, t Tier, dir string, onProgress func(float64)) (outPath string, outSize int64, err error) {
	if e := os.MkdirAll(dir, 0755); e != nil {
		return "", 0, errors.New("这个位置不让保存，请换一个保存位置")
	}
	// 文件名和原视频一样（统一成 .mp4），这样压完可以直接批量上传
	name := freshName(dir, strings.TrimSuffix(v.Name, filepath.Ext(v.Name)))
	final := filepath.Join(dir, name)
	part := final + ".part"
	if f, e := os.Create(part); e != nil {
		return "", 0, errors.New("这个位置不让保存，请换一个保存位置")
	} else {
		f.Close()
	}
	args := append([]string{"-i", v.Path}, encodeArgs(v, t, true)...)
	args = append(args, part)
	if err = runFfmpeg(ctx, ffmpeg, args, v.Seconds, onProgress); err != nil {
		os.Remove(part)
		return "", 0, err
	}
	st, e := os.Stat(part)
	if e != nil || st.Size() < 1024 {
		os.Remove(part)
		return "", 0, errors.New("没有生成出视频")
	}
	if e := os.Rename(part, final); e != nil {
		os.Remove(part)
		return "", 0, errors.New("这个位置不让保存，请换一个保存位置")
	}
	return final, st.Size(), nil
}

// 压好的视频放在这个名字的文件夹里
const outFolder = "压缩后"

// isOutFolder：是不是我们自己生成的文件夹（扫描时跳过，免得把压过的又压一遍）
func isOutFolder(name string) bool {
	return name == outFolder || strings.HasSuffix(name, "-"+outFolder)
}

// scanFolder 把文件夹里（含子文件夹）的视频都找出来。不是视频的文件、隐藏文件直接忽略。
func scanFolder(root string) []string {
	var found []string
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || isOutFolder(name)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasPrefix(name, ".") && videoExts[strings.ToLower(filepath.Ext(name))] && len(found) < 2000 {
			found = append(found, path)
		}
		return nil
	})
	return found
}

// destDir 决定这个视频压好后放哪个文件夹。
// 单独拖进来的：原视频旁边的「压缩后」；整个文件夹拖进来的：旁边再建一个「原文件夹名-压缩后」，里面的子文件夹照原样排。
// 用户自己选了位置的：放到那里（文件夹拖进来的仍保留子文件夹）。
func destDir(v Video, chosen string) string {
	sub := ""
	if v.Root != "" {
		if rel, err := filepath.Rel(v.Root, filepath.Dir(v.Path)); err == nil && rel != "." {
			sub = rel
		}
	}
	switch {
	case chosen != "":
		return filepath.Join(chosen, sub)
	case v.Root != "":
		return filepath.Join(filepath.Clean(v.Root)+"-"+outFolder, sub)
	default:
		return filepath.Join(filepath.Dir(v.Path), outFolder)
	}
}

// copyAsIs 把本来就够小的视频原样放一份到输出文件夹，这样那个文件夹就是可以直接上传的全套。
func copyAsIs(v Video, dir string) (string, int64, error) {
	if e := os.MkdirAll(dir, 0755); e != nil {
		return "", 0, errors.New("这个位置不让保存，请换一个保存位置")
	}
	ext := filepath.Ext(v.Name)
	name := freshName(dir, strings.TrimSuffix(v.Name, ext))
	name = strings.TrimSuffix(name, ".mp4") + ext
	final := filepath.Join(dir, name)
	if _, err := os.Stat(final); err == nil {
		return "", 0, errors.New("目标位置已经有同名文件")
	}
	src, err := os.Open(v.Path)
	if err != nil {
		return "", 0, errors.New("原视频读不了")
	}
	defer src.Close()
	dst, err := os.Create(final + ".part")
	if err != nil {
		return "", 0, errors.New("这个位置不让保存，请换一个保存位置")
	}
	n, err := io.Copy(dst, src)
	dst.Close()
	if err != nil {
		os.Remove(final + ".part")
		return "", 0, errors.New(explain(err.Error()))
	}
	if err := os.Rename(final+".part", final); err != nil {
		os.Remove(final + ".part")
		return "", 0, errors.New("这个位置不让保存，请换一个保存位置")
	}
	return final, n, nil
}

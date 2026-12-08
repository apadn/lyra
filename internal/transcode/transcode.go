package transcode

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strconv"
)

type Transcoder struct {
	FFmpegPath string
}

func New(ffmpegPath string) *Transcoder {
	return &Transcoder{FFmpegPath: ffmpegPath}
}

func (t *Transcoder) Available() bool {
	_, err := exec.LookPath(t.FFmpegPath)
	return err == nil
}

type Options struct {
	Format  string
	BitRate int
}

// ContentType and extension supported for transcoded output.
func (o Options) contentType() string {
	switch o.Format {
	case "mp3":
		return "audio/mpeg"
	case "opus":
		return "audio/ogg"
	case "aac":
		return "audio/aac"
	case "flac":
		return "audio/flac"
	}
	return "application/octet-stream"
}

// Stream pipes a transcoded rendition straight to the client. Transcoding is
// required when a client cannot decode the source codec or has a bitrate cap.
func (t *Transcoder) Stream(ctx context.Context, srcPath string, opts Options, w http.ResponseWriter) error {
	args := []string{"-hide_banner", "-loglevel", "error", "-i", srcPath, "-map", "0:a:0", "-vn", "-sn", "-dn"}
	br := opts.BitRate
	if br <= 0 {
		br = 192
	}
	switch opts.Format {
	case "opus":
		if br < 32 {
			br = 96
		}
		args = append(args, "-c:a", "libopus", "-b:a", strconv.Itoa(br)+"k", "-f", "ogg", "pipe:1")
	case "aac":
		args = append(args, "-c:a", "aac", "-b:a", strconv.Itoa(br)+"k", "-f", "adts", "pipe:1")
	case "flac":
		args = append(args, "-c:a", "flac", "-f", "flac", "pipe:1")
	default:
		args = append(args, "-c:a", "libmp3lame", "-b:a", strconv.Itoa(br)+"k", "-f", "mp3", "pipe:1")
	}

	cmd := exec.CommandContext(ctx, t.FFmpegPath, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr tailBuffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return err
	}

	w.Header().Set("Content-Type", opts.contentType())
	w.Header().Set("Accept-Ranges", "none")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)

	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 64*1024)
	for {
		n, rerr := stdout.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				return nil
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if rerr != nil {
			if rerr != io.EOF {
				_ = cmd.Wait()
				return fmt.Errorf("transcode read: %w (%s)", rerr, stderr.String())
			}
			break
		}
	}
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("ffmpeg: %w (%s)", err, stderr.String())
	}
	return nil
}

type tailBuffer struct{ b []byte }

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > 2048 {
		t.b = t.b[len(t.b)-2048:]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string { return string(t.b) }

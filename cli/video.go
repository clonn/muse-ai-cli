package main

// A single MJPEG video stream in a RIFF AVI container. One input image is one
// indexed frame. The stream time base controls how long each frame is shown.
import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func words(values ...uint32) []byte {
	var b bytes.Buffer
	for _, v := range values {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	return b.Bytes()
}
func riff(id string, parts ...[]byte) []byte {
	var b bytes.Buffer
	length := 0
	for _, p := range parts {
		length += len(p)
	}
	b.WriteString(id)
	b.Write(words(uint32(length)))
	for _, p := range parts {
		b.Write(p)
	}
	if length%2 != 0 {
		b.WriteByte(0)
	}
	return b.Bytes()
}
func jpegFrame(path string) ([]byte, image.Point, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, image.Point{}, e
	}
	defer f.Close()
	cfg, _, e := image.DecodeConfig(f)
	if e != nil || cfg.Width > 4096 || cfg.Height > 4096 || cfg.Width < 1 || cfg.Height < 1 {
		return nil, image.Point{}, failure("video_input", "Use PNG or JPEG frames up to 4096 × 4096.")
	}
	if _, e = f.Seek(0, 0); e != nil {
		return nil, image.Point{}, e
	}
	im, _, e := image.Decode(f)
	if e != nil {
		return nil, image.Point{}, e
	}
	var b bytes.Buffer
	if e = jpeg.Encode(&b, im, &jpeg.Options{Quality: 88}); e != nil {
		return nil, image.Point{}, e
	}
	return b.Bytes(), image.Pt(cfg.Width, cfg.Height), nil
}
func assemble(args []string) (fields, error) {
	fs := flag.NewFlagSet("video assemble", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	output := fs.String("output", "", "new AVI path")
	seconds := fs.Uint("seconds", 2, "duration per frame")
	if fs.Parse(args) != nil || !strings.EqualFold(filepath.Ext(*output), ".avi") || fs.NArg() < 1 || fs.NArg() > 120 || *seconds < 1 || *seconds > 60 {
		return nil, failure("invalid_arguments", "Use video assemble --output FILE.avi [--seconds 2] FRAME.png ... (1–120 equal-size frames, 1–60 seconds per frame).")
	}
	if _, e := os.Lstat(*output); !errors.Is(e, os.ErrNotExist) {
		return nil, failure("video_output", "Choose a new AVI output path.")
	}
	var frames, index bytes.Buffer
	var size image.Point
	var largest uint32
	for _, path := range fs.Args() {
		frame, p, e := jpegFrame(path)
		if e != nil {
			return nil, e
		}
		if size == (image.Point{}) {
			size = p
		}
		if p != size {
			return nil, failure("video_input", "All frames must have the same dimensions.")
		}
		if frames.Len()+len(frame) > 64<<20 {
			return nil, failure("video_input", "The encoded frames exceed 64 MiB. Use fewer or smaller frames.")
		}
		n := uint32(len(frame))
		if n > largest {
			largest = n
		}
		index.WriteString("00dc")
		index.Write(words(0x10, uint32(frames.Len()+4), n))
		frames.Write(riff("00dc", frame))
	}
	n, w, h, t := uint32(fs.NArg()), uint32(size.X), uint32(size.Y), uint32(*seconds)
	header := riff("avih", words(1000000*t, largest, 0, 0x10, n, 0, 1, largest, w, h, 0, 0, 0, 0))
	stream := riff("strh", []byte("vidsMJPG"), words(0, 0, 0, t, 1, 0, n, largest, 0xffffffff, 0, 0, w|(h<<16)))
	format := riff("strf", words(40, w, h, 1|(24<<16)), []byte("MJPG"), words(w*h*3, 0, 0, 0, 0))
	hdrl := riff("LIST", []byte("hdrl"), header, riff("LIST", []byte("strl"), stream, format))
	movie := riff("LIST", []byte("movi"), frames.Bytes())
	idx := riff("idx1", index.Bytes())
	tmp, e := os.CreateTemp(filepath.Dir(*output), ".muse-video-")
	if e != nil {
		return nil, e
	}
	defer os.Remove(tmp.Name())
	for _, b := range [][]byte{[]byte("RIFF"), words(uint32(4 + len(hdrl) + len(movie) + len(idx))), []byte("AVI "), hdrl, movie, idx} {
		if _, e = tmp.Write(b); e != nil {
			tmp.Close()
			return nil, e
		}
	}
	if e = tmp.Close(); e != nil {
		return nil, e
	}
	if e = os.Link(tmp.Name(), *output); e != nil {
		return nil, failure("video_output", "Could not publish the AVI. Choose an unused path on a filesystem that supports hard links.")
	}
	return fields{"path": *output, "format": "MJPEG AVI", "frames": n, "seconds": n * t, "width": w, "height": h}, nil
}

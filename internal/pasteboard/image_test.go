package pasteboard

import (
	"bytes"
	"image"
	"image/png"
	"log/slog"
	"strings"
	"testing"

	"github.com/tallica/wklejam/internal/history"
)

func testLog() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewTextHandler(&buf, nil)), &buf
}

func TestWithImageSizeReadsHeader(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	log, logged := testLog()
	c := withImageSize(history.Clip{Text: "caption", PNG: buf.Bytes()}, log)
	if c.Width != 3 || c.Height != 2 || len(c.PNG) == 0 || c.Text != "caption" {
		t.Fatalf("got %dx%d, %d PNG bytes, text %q", c.Width, c.Height, len(c.PNG), c.Text)
	}
	if logged.Len() != 0 {
		t.Fatalf("logged %q for a good image", logged)
	}
}

func TestWithImageSizeDropsAndLogsUndecodableImage(t *testing.T) {
	for name, text := range map[string]string{"with text": "cells", "image only": ""} {
		t.Run(name, func(t *testing.T) {
			log, logged := testLog()
			c := withImageSize(history.Clip{Text: text, PNG: []byte("not a png")}, log)
			if c.PNG != nil || c.Width != 0 || c.Height != 0 || c.Text != text {
				t.Fatalf("got %+v, want the text without an image", c)
			}
			if !strings.Contains(logged.String(), "does not decode") {
				t.Fatalf("logged %q, want the drop", logged)
			}
		})
	}
}

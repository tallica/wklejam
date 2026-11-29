package pasteboard

import (
	"bytes"
	"image/png"
	"log/slog"

	"github.com/tallica/wklejam/internal/history"
)

// withImageSize sets the clip's image size from its PNG header. An image that
// does not decode is logged and dropped, so that the clip's text can still be
// recorded.
func withImageSize(c history.Clip, log *slog.Logger) history.Clip {
	if len(c.PNG) == 0 {
		return c
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(c.PNG))
	if err != nil {
		log.Warn("drop a clipboard image that does not decode", "bytes", len(c.PNG), "text", c.Text != "", "err", err)
		c.PNG = nil
		return c
	}
	c.Width, c.Height = cfg.Width, cfg.Height
	return c
}

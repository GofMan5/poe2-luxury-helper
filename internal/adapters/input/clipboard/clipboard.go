// Package clipboard wraps golang.design/x/clipboard (CGO-free on desktop).
package clipboard

import (
	"context"
	"errors"
	"fmt"
	"sync"

	xclip "golang.design/x/clipboard"
)

// Client implements domain.Clipboard safely.
type Client struct {
	once    sync.Once
	initErr error
}

// New constructs a clipboard adapter.
func New() *Client {
	return &Client{}
}

func (c *Client) ensureInit() error {
	c.once.Do(func() {
		c.initErr = xclip.Init()
	})
	return c.initErr
}

// ReadText reads UTF-8 plain text from the OS clipboard.
func (c *Client) ReadText() (string, error) {
	if err := c.ensureInit(); err != nil {
		return "", fmt.Errorf("init clipboard: %w", err)
	}
	data, err := xclip.Read(context.Background(), xclip.FmtText)
	if errors.Is(err, xclip.ErrNoData) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read clipboard: %w", err)
	}
	return string(data), nil
}

// WriteText writes UTF-8 plain text to the OS clipboard.
func (c *Client) WriteText(text string) error {
	if err := c.ensureInit(); err != nil {
		return fmt.Errorf("init clipboard: %w", err)
	}
	if _, err := xclip.Write(context.Background(), xclip.FmtText, []byte(text)); err != nil {
		return fmt.Errorf("write clipboard: %w", err)
	}
	return nil
}

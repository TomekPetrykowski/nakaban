package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // register decoders for image.DecodeConfig
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"nakaban/internal/store"
	"nakaban/internal/workflow"
)

// Image types accepted for upload, by sniffed MIME type, with their file extension.
var imageTypes = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// AddImage stores an uploaded image and attaches it to a card. The content decides the type,
// not the file name; at most max bytes are read.
func (s *Service) AddImage(ctx context.Context, actor workflow.Actor, ref, name string, r io.Reader, max int64) (*store.Attachment, error) {
	data, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, invalid("the image is larger than %d MB", max>>20)
	}
	if len(data) == 0 {
		return nil, invalid("the file is empty")
	}
	mime := http.DetectContentType(data)
	ext, ok := imageTypes[mime]
	if !ok {
		return nil, invalid("only PNG, JPEG, GIF and WebP images can be attached")
	}
	var w, h int
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		w, h = cfg.Width, cfg.Height
	}

	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	if err := s.writeBlob(hash, ext, data); err != nil {
		return nil, err
	}

	name = cleanFileName(name, ext)
	var att *store.Attachment
	_, err = s.mutateCard(ctx, actor, ref, "card.updated", func(wr *writer, c *store.Card) error {
		att = &store.Attachment{
			CardID: c.ID, Name: name, Mime: mime, Size: int64(len(data)), SHA256: hash,
			Width: w, Height: h, CreatedBy: string(actor), CreatedAt: wr.now,
		}
		return wr.tx.InsertAttachment(att)
	})
	if err != nil {
		return nil, err
	}
	return att, nil
}

// File is an attachment ready to be served.
type File struct {
	*store.Attachment
	Path string
}

// OpenFile finds an attachment's file on disk.
func (s *Service) OpenFile(ctx context.Context, id int64) (*File, error) {
	var a *store.Attachment
	err := s.read(ctx, func(tx *store.Tx) error {
		var err error
		a, err = tx.AttachmentByID(id)
		return notFoundAs(err, "file")
	})
	if err != nil {
		return nil, err
	}
	return &File{Attachment: a, Path: s.blobPath(a.SHA256, imageTypes[a.Mime])}, nil
}

func (s *Service) blobPath(hash, ext string) string {
	return filepath.Join(s.fileDir, hash[:2], hash+ext)
}

// writeBlob stores data under its hash unless it is already there. Same content, same file.
func (s *Service) writeBlob(hash, ext string, data []byte) error {
	path := s.blobPath(hash, ext)
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("store upload: %w", err)
	}
	return nil
}

func cleanFileName(name, ext string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	if name == "" || name == "." || name == "/" {
		name = "image" + ext
	}
	if len(name) > 120 {
		name = name[:120]
	}
	return name
}

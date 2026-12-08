package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"nabakan/internal/events"
	"nabakan/internal/service"
	"nabakan/internal/store"
	"nabakan/internal/workflow"
)

func TestUpload(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db, events.NewHub(), t.TempDir())
	if _, err := svc.CreateBoard(ctx, workflow.User, service.BoardInput{Name: "a", Slug: "a", Key: "A"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateCard(ctx, workflow.User, "a", service.CardInput{Title: "x"}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(Handler(svc, slog.New(slog.DiscardHandler), Options{MaxUpload: 1 << 20}))
	defer srv.Close()

	send := func(name string, data []byte) (int, string) {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		fw, _ := mw.CreateFormFile("file", name)
		fw.Write(data)
		mw.Close()
		res, err := http.Post(srv.URL+"/api/cards/A-1/attachments", mw.FormDataContentType(), &body)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}

	var pngData bytes.Buffer
	png.Encode(&pngData, image.NewRGBA(image.Rect(0, 0, 3, 2)))

	status, body := send("../../shot.png", pngData.Bytes())
	if status != 201 || !strings.Contains(body, `"name":"shot.png"`) || !strings.Contains(body, `"w":3,"h":2`) {
		t.Fatalf("upload: %d %s", status, body)
	}
	var att struct{ ID int64 }
	json.Unmarshal([]byte(body), &att)

	if status, body := send("evil.png", []byte("<svg onload=alert(1)>")); status != 400 {
		t.Fatalf("non-image accepted: %d %s", status, body)
	}

	res, err := http.Get(srv.URL + "/files/" + strconv.FormatInt(att.ID, 10))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/png" || !bytes.Equal(got, pngData.Bytes()) {
		t.Fatalf("serve: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}

	c, err := svc.GetCard(ctx, "A-1")
	if err != nil || len(c.Files) != 1 {
		t.Fatalf("card files: %v %v", err, c)
	}
}

package bot

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func TestGroupAndSync(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var calls []string
	client, _ := botmock.New(func(method string, r *http.Request) (int, string) {
		calls = append(calls, method)
		if method == "getUpdates" {
			cancel()
			return 200, `{"ok":true,"result":[]}`
		}
		var p api.SetMyCommandsParams
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		if len(p.Commands) != 1 || p.Commands[0].Command != "status" || *p.LanguageCode != "es" || p.Scope == nil {
			t.Fatal(p)
		}
		return 200, `{"ok":true,"result":true}`
	})
	app := New(client)
	mw := func(name string) Middleware {
		return func(next updates.Handler) updates.Handler {
			return func(ctx context.Context, u *models.Update) error { calls = append(calls, name); return next(ctx, u) }
		}
	}
	h := func(c *Context) error { calls = append(calls, "hit"); return nil }
	admin := app.Group(mw("admin")).Group(mw("nested"))
	admin.Command("status", h).Description("Estado")
	admin.OnVoice(h)
	app.Command("hidden", h)
	app.OnVideo(h)
	app.SyncCommands(MenuOptions{LanguageCode: "es", Scope: models.Ptr(models.NewBotCommandScope(&models.BotCommandScopeDefault{}))})
	handle, err := app.Handler()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []*models.Message{{Voice: &models.Voice{}}, {Video: &models.Video{}}} {
		if err := handle(ctx, &models.Update{Message: m}); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if strings.Join(calls, ",") != "admin,nested,hit,hit,setMyCommands,getUpdates" {
		t.Fatal(calls)
	}
	app.Group(nil).OnSticker(h)
	if _, err := app.Handler(); err == nil {
		t.Fatal("nil middleware")
	}
}
func TestEscapedText(t *testing.T) {
	var messages []string
	client, _ := botmock.New(func(method string, r *http.Request) (int, string) {
		var p api.SendMessageParams
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		messages = append(messages, p.Text)
		return 200, `{"ok":true,"result":{"message_id":1}}`
	})
	c := &Context{Context: context.Background(), Client: client, Update: &models.Update{Message: &models.Message{MessageID: 1, Chat: &models.Chat{ID: 2}}}}
	if err := c.ReplyHTMLf("<b>%s</b> %%", "<>&"); err != nil {
		t.Fatal(err)
	}
	if err := c.SendMarkdownV2f("*%s*", "_[x]"); err != nil {
		t.Fatal(err)
	}
	if err := c.SendHTMLf("%s"); err == nil {
		t.Fatal("missing arg")
	}
	if strings.Join(messages, ",") != `<b>&lt;&gt;&amp;</b> %,*\_\[x\]*` {
		t.Fatal(messages)
	}
}
func TestFileHelpers(t *testing.T) {
	var count int
	client, _ := botmock.New(func(method string, r *http.Request) (int, string) {
		if err := r.ParseMultipartForm(4096); err != nil {
			t.Fatal(err)
		}
		defer r.MultipartForm.RemoveAll()
		file, h, err := r.FormFile("upload")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil || string(data) != "test" || h.Filename != "test.bin" || r.FormValue("message_thread_id") != "3" || r.FormValue(strings.ToLower(strings.TrimPrefix(method, "send"))) != "attach://upload" {
			t.Fatal(h, err, r.Form)
		}
		count++
		return 200, `{"ok":true,"result":{"message_id":1}}`
	})
	c := &Context{Context: context.Background(), Client: client, Update: &models.Update{Message: &models.Message{MessageThreadID: models.Ptr(int64(3)), Chat: &models.Chat{ID: 1}}}}
	path := filepath.Join(t.TempDir(), "test.bin")
	if err := os.WriteFile(path, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.SendDocumentFile(path); err != nil {
		t.Fatal(err)
	}
	if err := c.SendPhotoBytes([]byte("test"), "test.bin"); err != nil {
		t.Fatal(err)
	}
	if err := c.SendVideoReader(strings.NewReader("test"), "test.bin"); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatal(count)
	}
}

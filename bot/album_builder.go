package bot

import (
	"errors"
	"strings"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

// AlbumBuilder builds an outgoing group. Use nil for an item without a caption.
type AlbumBuilder struct {
	items   []albumItem
	options MessageBuilder
}

type albumItem struct {
	kind, ref, photo string
	caption          *MessageBuilder
}

func Album() *AlbumBuilder { return &AlbumBuilder{} }

func (a *AlbumBuilder) Photo(ref string, caption *MessageBuilder) *AlbumBuilder {
	a.items = append(a.items, albumItem{kind: "photo", ref: ref, caption: caption})
	return a
}

func (a *AlbumBuilder) Video(ref string, caption *MessageBuilder) *AlbumBuilder {
	a.items = append(a.items, albumItem{kind: "video", ref: ref, caption: caption})
	return a
}

func (a *AlbumBuilder) LivePhoto(ref, photo string, caption *MessageBuilder) *AlbumBuilder {
	a.items = append(a.items, albumItem{kind: "livephoto", ref: ref, photo: photo, caption: caption})
	return a
}

func (a *AlbumBuilder) Document(ref string, caption *MessageBuilder) *AlbumBuilder {
	a.items = append(a.items, albumItem{kind: "document", ref: ref, caption: caption})
	return a
}

func (a *AlbumBuilder) Audio(ref string, caption *MessageBuilder) *AlbumBuilder {
	a.items = append(a.items, albumItem{kind: "audio", ref: ref, caption: caption})
	return a
}

func (a *AlbumBuilder) Silent() *AlbumBuilder          { a.options.Silent(); return a }
func (a *AlbumBuilder) Protect() *AlbumBuilder         { a.options.Protect(); return a }
func (a *AlbumBuilder) ReplyTo(id int64) *AlbumBuilder { a.options.ReplyTo(id); return a }

// Build validates the group and creates a fresh request.
func (a *AlbumBuilder) Build(chat models.ChatID) (*gotelegrambotapi.SendMediaGroupParams, error) {
	if a == nil || len(a.items) < 2 || len(a.items) > 10 {
		return nil, errors.New("bot: album requires 2 to 10 items")
	}
	opts := a.options.Build(chat)
	p := &gotelegrambotapi.SendMediaGroupParams{ChatID: chat, DisableNotification: opts.DisableNotification, ProtectContent: opts.ProtectContent, ReplyParameters: opts.ReplyParameters}
	first := a.items[0].kind
	for _, item := range a.items {
		if strings.TrimSpace(item.ref) == "" || (item.kind == "livephoto" && strings.TrimSpace(item.photo) == "") {
			return nil, errors.New("bot: missing album media reference")
		}
		if item.kind != first && (first == "audio" || first == "document" || item.kind == "audio" || item.kind == "document") {
			return nil, errors.New("bot: audio and document albums require a single media type")
		}
		var caption *string
		var entities *[]*models.MessageEntity
		if b := item.caption; b != nil {
			if b.markup != nil || b.silent || b.protect || b.replyTo != nil {
				return nil, errors.New("bot: album captions cannot have keyboards or delivery options; set delivery options on the album")
			}
			text, spans := b.body.Build()
			if text != "" {
				caption = &text
			}
			if len(spans) > 0 {
				entities = &spans
			}
		}
		var media models.MediaGroupItemVariant
		switch item.kind {
		case "photo":
			media = &models.InputMediaPhoto{Media: item.ref, Caption: caption, CaptionEntities: entities}
		case "video":
			media = &models.InputMediaVideo{Media: item.ref, Caption: caption, CaptionEntities: entities}
		case "livephoto":
			media = &models.InputMediaLivePhoto{Media: item.ref, Photo: item.photo, Caption: caption, CaptionEntities: entities}
		case "document":
			media = &models.InputMediaDocument{Media: item.ref, Caption: caption, CaptionEntities: entities}
		case "audio":
			media = &models.InputMediaAudio{Media: item.ref, Caption: caption, CaptionEntities: entities}
		}
		p.Media = append(p.Media, models.NewMediaGroupItem(media))
	}
	return p, nil
}

// SendAlbum sends a group in the current chat and topic.
func (c *Context) SendAlbum(a *AlbumBuilder, files ...gotelegrambotapi.Attachment) error {
	target, err := c.messageParams(Message(""))
	if err != nil {
		return err
	}
	p, err := a.Build(*target.ChatID)
	if err != nil {
		return err
	}
	p.BusinessConnectionID = target.BusinessConnectionID
	p.MessageThreadID = target.MessageThreadID
	p.DirectMessagesTopicID = target.DirectMessagesTopicID
	_, err = c.Client.SendMediaGroup(c.Context, p, files...)
	return err
}

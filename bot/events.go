package bot

import "github.com/tauweb/gotelegrambotapi/models"

func (g *RouteGroup) OnSticker(h Handler, m ...Middleware) {
	g.Group(m...).add("Sticker", func(u *models.Update) bool { return u.Message != nil && u.Message.Sticker != nil }, h)
}
func (g *RouteGroup) OnVideo(h Handler, m ...Middleware) {
	g.Group(m...).add("Video", func(u *models.Update) bool { return u.Message != nil && u.Message.Video != nil }, h)
}
func (g *RouteGroup) OnVoice(h Handler, m ...Middleware) {
	g.Group(m...).add("Voice", func(u *models.Update) bool { return u.Message != nil && u.Message.Voice != nil }, h)
}
func (g *RouteGroup) OnContact(h Handler, m ...Middleware) {
	g.Group(m...).add("Contact", func(u *models.Update) bool { return u.Message != nil && u.Message.Contact != nil }, h)
}
func (g *RouteGroup) OnLocation(h Handler, m ...Middleware) {
	g.Group(m...).add("Location", func(u *models.Update) bool { return u.Message != nil && u.Message.Location != nil }, h)
}
func (g *RouteGroup) OnPayment(h Handler, m ...Middleware) {
	g.Group(m...).add("Payment", func(u *models.Update) bool { return u.Message != nil && u.Message.SuccessfulPayment != nil }, h)
}
func (g *RouteGroup) OnNewMember(h Handler, m ...Middleware) {
	g.Group(m...).add("NewMember", func(u *models.Update) bool { return u.Message != nil && u.Message.NewChatMembers != nil }, h)
}
func (g *RouteGroup) OnLeftMember(h Handler, m ...Middleware) {
	g.Group(m...).add("LeftMember", func(u *models.Update) bool { return u.Message != nil && u.Message.LeftChatMember != nil }, h)
}
func (g *RouteGroup) OnEditedMessage(h Handler, m ...Middleware) {
	g.Group(m...).add("edited", Edited, h)
}
func (g *RouteGroup) OnInlineQuery(h Handler, m ...Middleware) {
	g.Group(m...).add("inline", func(u *models.Update) bool { return u.InlineQuery != nil }, h)
}
func (g *RouteGroup) OnReaction(h Handler, m ...Middleware) {
	g.Group(m...).add("reaction", func(u *models.Update) bool { return u.MessageReaction != nil || u.MessageReactionCount != nil }, h)
}
func (g *RouteGroup) OnAudio(h Handler, m ...Middleware) {
	g.Group(m...).add("Audio", func(u *models.Update) bool { return u.Message != nil && u.Message.Audio != nil }, h)
}
func (g *RouteGroup) OnAnimation(h Handler, m ...Middleware) {
	g.Group(m...).add("Animation", func(u *models.Update) bool { return u.Message != nil && u.Message.Animation != nil }, h)
}
func (g *RouteGroup) OnVideoNote(h Handler, m ...Middleware) {
	g.Group(m...).add("VideoNote", func(u *models.Update) bool { return u.Message != nil && u.Message.VideoNote != nil }, h)
}
func (g *RouteGroup) OnCallback(h Handler, m ...Middleware) {
	g.Group(m...).add("callback", func(u *models.Update) bool { return u.CallbackQuery != nil }, h)
}
func (g *RouteGroup) OnEditedChannelPost(h Handler, m ...Middleware) {
	g.Group(m...).add("channelEdit", func(u *models.Update) bool { return u.EditedChannelPost != nil }, h)
}
func (g *RouteGroup) OnShipping(h Handler, m ...Middleware) {
	g.Group(m...).add("shipping", func(u *models.Update) bool { return u.ShippingQuery != nil }, h)
}
func (g *RouteGroup) OnPreCheckout(h Handler, m ...Middleware) {
	g.Group(m...).add("checkout", func(u *models.Update) bool { return u.PreCheckoutQuery != nil }, h)
}
func (g *RouteGroup) OnBoost(h Handler, m ...Middleware) {
	g.Group(m...).add("boost", func(u *models.Update) bool { return u.ChatBoost != nil }, h)
}
func (g *RouteGroup) OnBoostRemoved(h Handler, m ...Middleware) {
	g.Group(m...).add("boostRemoved", func(u *models.Update) bool { return u.RemovedChatBoost != nil }, h)
}
func (g *RouteGroup) OnChannelPost(h Handler, m ...Middleware) {
	g.Group(m...).add("ChannelPost", func(u *models.Update) bool { return u.ChannelPost != nil }, h)
}
func (g *RouteGroup) OnPoll(h Handler, m ...Middleware) {
	g.Group(m...).add("Poll", func(u *models.Update) bool { return u.Poll != nil }, h)
}
func (g *RouteGroup) OnPollAnswer(h Handler, m ...Middleware) {
	g.Group(m...).add("PollAnswer", func(u *models.Update) bool { return u.PollAnswer != nil }, h)
}
func (g *RouteGroup) OnChatMember(h Handler, m ...Middleware) {
	g.Group(m...).add("ChatMember", func(u *models.Update) bool { return u.ChatMember != nil }, h)
}
func (g *RouteGroup) OnMyChatMember(h Handler, m ...Middleware) {
	g.Group(m...).add("MyChatMember", func(u *models.Update) bool { return u.MyChatMember != nil }, h)
}
func (g *RouteGroup) OnChatJoinRequest(h Handler, m ...Middleware) {
	g.Group(m...).add("ChatJoinRequest", func(u *models.Update) bool { return u.ChatJoinRequest != nil }, h)
}

func (g *RouteGroup) OnMedia(h Handler, m ...Middleware) {
	g.Group(m...).add("media", func(u *models.Update) bool { return u.Message != nil && Media(u) }, h)
}
func (g *RouteGroup) OnReply(h Handler, m ...Middleware) {
	g.Group(m...).add("reply", func(u *models.Update) bool { return u.Message != nil && Reply(u) }, h)
}
func (g *RouteGroup) OnForward(h Handler, m ...Middleware) {
	g.Group(m...).add("forward", func(u *models.Update) bool { return u.Message != nil && u.Message.ForwardOrigin != nil }, h)
}
func (g *RouteGroup) OnTopic(h Handler, m ...Middleware) {
	g.Group(m...).add("topic", func(u *models.Update) bool {
		m := u.Message
		return m != nil && (m.ForumTopicCreated != nil || m.ForumTopicEdited != nil || m.ForumTopicClosed != nil || m.ForumTopicReopened != nil || m.GeneralForumTopicHidden != nil || m.GeneralForumTopicUnhidden != nil)
	}, h)
}

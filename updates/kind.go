package updates

// Kind identifies an update event in an allowed_updates filter.
type Kind string

const (
	Message                  Kind = "message"
	EditedMessage            Kind = "edited_message"
	ChannelPost              Kind = "channel_post"
	EditedChannelPost        Kind = "edited_channel_post"
	BusinessConnection       Kind = "business_connection"
	BusinessMessage          Kind = "business_message"
	EditedBusinessMessage    Kind = "edited_business_message"
	DeletedBusinessMessages  Kind = "deleted_business_messages"
	GuestMessage             Kind = "guest_message"
	MessageReaction          Kind = "message_reaction"
	MessageReactionCount     Kind = "message_reaction_count"
	InlineQuery              Kind = "inline_query"
	ChosenInlineResult       Kind = "chosen_inline_result"
	CallbackQuery            Kind = "callback_query"
	WidgetQuery              Kind = "widget_query"
	SharedWidgetQuery        Kind = "shared_widget_query"
	ShippingQuery            Kind = "shipping_query"
	PreCheckoutQuery         Kind = "pre_checkout_query"
	PurchasedPaidMedia       Kind = "purchased_paid_media"
	PollUpdate               Kind = "poll"
	PollAnswer               Kind = "poll_answer"
	MyChatMember             Kind = "my_chat_member"
	ChatMember               Kind = "chat_member"
	ChatJoinRequest          Kind = "chat_join_request"
	ChatBoost                Kind = "chat_boost"
	RemovedChatBoost         Kind = "removed_chat_boost"
	ManagedBot               Kind = "managed_bot"
	Subscription             Kind = "subscription"
	StoppedMessageGeneration Kind = "stopped_message_generation"
)

// Allow builds an allowed_updates filter for polling or webhook registration.
// With no arguments it sends an explicit empty array. Use nil to omit the filter.
func Allow(kinds ...Kind) *[]string {
	names := make([]string, len(kinds))
	for i, kind := range kinds {
		names[i] = string(kind)
	}
	return &names
}

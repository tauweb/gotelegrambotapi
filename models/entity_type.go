package models

// MessageEntityType classifies a text span. Unknown incoming spans are retained.
type MessageEntityType string

const (
	MessageEntityMention              MessageEntityType = "mention"
	MessageEntityHashtag              MessageEntityType = "hashtag"
	MessageEntityCashtag              MessageEntityType = "cashtag"
	MessageEntityBotCommand           MessageEntityType = "bot_command"
	MessageEntityURL                  MessageEntityType = "url"
	MessageEntityEmail                MessageEntityType = "email"
	MessageEntityPhoneNumber          MessageEntityType = "phone_number"
	MessageEntityBankCardNumber       MessageEntityType = "bank_card_number"
	MessageEntityTONAddress           MessageEntityType = "ton_address"
	MessageEntityBold                 MessageEntityType = "bold"
	MessageEntityItalic               MessageEntityType = "italic"
	MessageEntityUnderline            MessageEntityType = "underline"
	MessageEntityStrikethrough        MessageEntityType = "strikethrough"
	MessageEntitySpoiler              MessageEntityType = "spoiler"
	MessageEntityBlockquote           MessageEntityType = "blockquote"
	MessageEntityExpandableBlockquote MessageEntityType = "expandable_blockquote"
	MessageEntityCode                 MessageEntityType = "code"
	MessageEntityPre                  MessageEntityType = "pre"
	MessageEntityTextLink             MessageEntityType = "text_link"
	MessageEntityTextMention          MessageEntityType = "text_mention"
	MessageEntityCustomEmoji          MessageEntityType = "custom_emoji"
	MessageEntityDateTime             MessageEntityType = "date_time"
)

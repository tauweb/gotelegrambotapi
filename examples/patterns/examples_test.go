package patterns_test

import (
	"fmt"

	"github.com/tauweb/telegrambotapi"
	"github.com/tauweb/telegrambotapi/models"
)

func Example_messageEntities() {
	var builder models.EntityBuilder
	text, entities := builder.Text("\U0001F680 ").Bold("Ready").Build()
	params := telegrambotapi.SendMessageParams{
		Text:     text,
		Entities: &entities,
		// Pass Entities instead of ParseMode to avoid markup escaping.
	}
	fmt.Printf("%+q\n", params.Text)
	fmt.Println((*params.Entities)[0].Offset)
	// Output:
	// "\U0001f680 Ready"
	// 3
}

func Example_rateLimit() {
	// Simulate a Telegram error, possibly wrapped by the application.
	err := fmt.Errorf("send notification: %w", &telegrambotapi.APIError{
		ErrorCode:  429,
		Parameters: telegrambotapi.ResponseParameters{RetryAfter: 3},
	})
	if delay, ok := telegrambotapi.RetryAfter(err); ok {
		fmt.Println("Retry no sooner than", delay)
	}
	// The SDK does not retry the send. Avoid blind retries on transport
	// errors: Telegram may have accepted the send before the connection failed.
	// Output: Retry no sooner than 3s
}

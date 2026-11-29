package domain

import (
	"encoding/json"
	"testing"
)

func TestIdempotencyHashUsesTypedInput(t *testing.T) {
	decode := func(body string) CreateInput {
		t.Helper()
		var input CreateInput
		if err := json.Unmarshal([]byte(body), &input); err != nil {
			t.Fatal(err)
		}
		return input
	}
	first := decode(`{"recipient":"+905551234567","channel":"sms","content":"hello","priority":"normal"}`)
	reordered := decode(`{ "priority": "normal", "content": "hello", "channel": "sms", "recipient": "+905551234567" }`)
	hash, err := HashCreate(first)
	if err != nil {
		t.Fatal(err)
	}
	same, err := HashCreate(reordered)
	if err != nil || same != hash {
		t.Fatalf("equivalent JSON changed the hash: %x, %v", same, err)
	}

	for _, change := range []struct {
		name string
		edit func(*CreateInput)
	}{
		{"recipient", func(input *CreateInput) { input.Recipient = "+905551234568" }},
		{"channel", func(input *CreateInput) { input.Channel = ChannelPush }},
		{"content", func(input *CreateInput) { input.Content = "hello " }},
		{"priority", func(input *CreateInput) { input.Priority = PriorityHigh }},
	} {
		t.Run(change.name, func(t *testing.T) {
			input := first
			change.edit(&input)
			got, err := HashCreate(input)
			if err != nil || got == hash {
				t.Fatalf("changed %s hash = %x, err = %v", change.name, got, err)
			}
		})
	}
}

func TestIdempotencyHashSeparatesOperationsAndBatchOrder(t *testing.T) {
	first := CreateInput{Recipient: "+905551234567", Channel: ChannelSMS, Content: "first", Priority: PriorityNormal}
	second := first
	second.Content = "second"
	hashBatch := func(inputs ...CreateInput) [32]byte {
		t.Helper()
		hash, err := HashCreateBatch(inputs)
		if err != nil {
			t.Fatal(err)
		}
		return hash
	}
	single, err := HashCreate(first)
	if err != nil {
		t.Fatal(err)
	}
	if single == hashBatch(first) {
		t.Fatal("single and one-member batch hashes share the same scope")
	}
	if hashBatch(first, second) == hashBatch(second, first) {
		t.Fatal("reordering batch items left the hash unchanged")
	}
	if hashBatch(first, second) == hashBatch(first, first) {
		t.Fatal("changing a batch item left the hash unchanged")
	}
}

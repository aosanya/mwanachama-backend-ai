package ai

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/aosanya/mwanachama-backend-ai/models"
)

func imagePart(mediaType string, size int) ChatPart {
	return ChatPart{Type: "image", MediaType: mediaType, Data: base64.StdEncoding.EncodeToString(make([]byte, size))}
}

func pictureInput(parts ...ChatPart) ChatInput {
	return ChatInput{Messages: []ChatMessage{{Role: roleUser, Content: "mark this", Parts: parts}}}
}

func wireJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestAnImagePartIsWrittenForOpenAIAsAnImageURLDataURL(t *testing.T) {
	in := pictureInput(imagePart("image/png", 3))
	got := wireJSON(t, openAIMessages(chatRequest(in, 0)))
	want := `[{"content":[{"text":"mark this","type":"text"},{"image_url":{"url":"data:image/png;base64,AAAA"},"type":"image_url"}],"role":"user"}]`
	if got != want {
		t.Fatalf("body = %s\nwant   %s", got, want)
	}
}

func TestAnImagePartIsWrittenForAnthropicAsAnImageBlock(t *testing.T) {
	in := pictureInput(imagePart("image/jpeg", 3))
	_, messages := anthropicMessages(chatRequest(in, 0))
	got := wireJSON(t, messages)
	want := `[{"content":[{"text":"mark this","type":"text"},{"source":{"data":"AAAA","media_type":"image/jpeg","type":"base64"},"type":"image"}],"role":"user"}]`
	if got != want {
		t.Fatalf("body = %s\nwant   %s", got, want)
	}
}

func TestATextPartIsWrittenAfterTheContentForBothProviders(t *testing.T) {
	in := ChatInput{Messages: []ChatMessage{{Role: roleUser, Content: "one", Parts: []ChatPart{{Type: "text", Text: "two"}}}}}
	if got := wireJSON(t, openAIMessages(chatRequest(in, 0))); !strings.Contains(got, `[{"text":"one","type":"text"},{"text":"two","type":"text"}]`) {
		t.Fatalf("openai = %s", got)
	}
	_, messages := anthropicMessages(chatRequest(in, 0))
	if got := wireJSON(t, messages); !strings.Contains(got, `[{"text":"one","type":"text"},{"text":"two","type":"text"}]`) {
		t.Fatalf("anthropic = %s", got)
	}
}

func TestATextOnlyMessageIsWrittenExactlyAsBefore(t *testing.T) {
	in := validChatInput()
	if got := wireJSON(t, openAIMessages(chatRequest(in, 0))); got != `[{"content":"hi","role":"user"}]` {
		t.Fatalf("openai = %s", got)
	}
	_, messages := anthropicMessages(chatRequest(in, 0))
	if got := wireJSON(t, messages); got != `[{"content":"hi","role":"user"}]` {
		t.Fatalf("anthropic = %s", got)
	}
}

func TestAUserMessageMayCarryOnlyAPicture(t *testing.T) {
	in := ChatInput{Messages: []ChatMessage{{Role: roleUser, Parts: []ChatPart{imagePart("image/png", 3)}}}}
	if err := checkChat(enabledChatAccount(), in); err != nil {
		t.Fatalf("refused: %v", err)
	}
	got := wireJSON(t, openAIMessages(chatRequest(in, 0)))
	if strings.Contains(got, `"type":"text"`) {
		t.Fatalf("an empty content wrote a text block: %s", got)
	}
}

func TestPicturesWithinTheLimitsAreAccepted(t *testing.T) {
	parts := make([]ChatPart, 0, maxChatImages)
	for range maxChatImages {
		parts = append(parts, imagePart("image/png", maxImageBytes))
	}
	if err := checkChat(enabledChatAccount(), pictureInput(parts...)); err != nil {
		t.Fatalf("six images of the largest size: %v", err)
	}
}

func TestAPictureAboveTheLimitsOrOfTheWrongKindIsRefused(t *testing.T) {
	seven := make([]ChatPart, 0, maxChatImages+1)
	for range maxChatImages + 1 {
		seven = append(seven, imagePart("image/png", 3))
	}
	cases := map[string]ChatInput{
		"seven images":                 pictureInput(seven...),
		"an image too big":             pictureInput(imagePart("image/png", maxImageBytes+1)),
		"a gif":                        pictureInput(imagePart("image/gif", 3)),
		"no media type":                pictureInput(imagePart("", 3)),
		"data that is not base64":      pictureInput(ChatPart{Type: "image", MediaType: "image/png", Data: "%%%"}),
		"no data":                      pictureInput(ChatPart{Type: "image", MediaType: "image/png"}),
		"an unknown part type":         pictureInput(ChatPart{Type: "audio", Text: "x"}),
		"a text part with no text":     pictureInput(ChatPart{Type: "text"}),
		"a picture from the assistant": {Messages: []ChatMessage{{Role: roleAssistant, Content: "x", Parts: []ChatPart{imagePart("image/png", 3)}}}},
	}
	for name, in := range cases {
		if err := checkChat(enabledChatAccount(), in); !errors.Is(err, ErrInvalidChat) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestImagesCountAcrossAllMessagesOfTheCall(t *testing.T) {
	in := ChatInput{}
	for range maxChatImages + 1 {
		in.Messages = append(in.Messages, ChatMessage{Role: roleUser, Parts: []ChatPart{imagePart("image/png", 3)}})
	}
	if err := checkChat(enabledChatAccount(), in); !errors.Is(err, ErrInvalidChat) {
		t.Fatalf("err = %v", err)
	}
}

func TestTextPartsCountAgainstTheTotalSizeCap(t *testing.T) {
	in := ChatInput{Messages: []ChatMessage{{Role: roleUser, Content: "x", Parts: []ChatPart{{Type: "text", Text: strings.Repeat("a", maxChatBytes)}}}}}
	if err := checkChat(enabledChatAccount(), in); !errors.Is(err, ErrInvalidChat) {
		t.Fatalf("err = %v", err)
	}
}

func TestChatPartIsTheModelsType(t *testing.T) {
	var _ models.ChatPart = ChatPart{}
}

package ai

import (
	"encoding/base64"
	"strings"
)

const (
	partText      = "text"
	partImage     = "image"
	mediaPNG      = "image/png"
	mediaJPEG     = "image/jpeg"
	maxChatImages = 6
	maxImageBytes = 3 << 19
)

func isPicture(p ChatPart) bool {
	return p.Type == partImage
}

func openAIContent(m Message) any {
	if len(m.Parts) == 0 {
		return m.Content
	}
	return contentBlocks(m, openAIImage)
}

func anthropicContent(m Message) any {
	if len(m.Parts) == 0 {
		return m.Content
	}
	return contentBlocks(m, anthropicImage)
}

func contentBlocks(m Message, image func(ChatPart) map[string]any) []map[string]any {
	var blocks []map[string]any
	if strings.TrimSpace(m.Content) != "" {
		blocks = append(blocks, map[string]any{"type": partText, "text": m.Content})
	}
	for _, p := range m.Parts {
		if isPicture(p) {
			blocks = append(blocks, image(p))
			continue
		}
		blocks = append(blocks, map[string]any{"type": partText, "text": p.Text})
	}
	return blocks
}

func openAIImage(p ChatPart) map[string]any {
	url := "data:" + p.MediaType + ";base64," + p.Data
	return map[string]any{"type": "image_url", "image_url": map[string]any{"url": url}}
}

func anthropicImage(p ChatPart) map[string]any {
	source := map[string]any{"type": "base64", "media_type": p.MediaType, "data": p.Data}
	return map[string]any{"type": partImage, "source": source}
}

func partsTextBytes(parts []ChatPart) int {
	size := 0
	for _, p := range parts {
		size += len(p.Text)
	}
	return size
}

func validParts(n int, parts []ChatPart) error {
	for _, p := range parts {
		switch p.Type {
		case partText:
			if strings.TrimSpace(p.Text) == "" {
				return invalidChat("message %d: a text part needs its text", n)
			}
		case partImage:
			if err := validImage(n, p); err != nil {
				return err
			}
		default:
			return invalidChat("message %d: a part is text or image", n)
		}
	}
	return nil
}

func validImage(n int, p ChatPart) error {
	if p.MediaType != mediaPNG && p.MediaType != mediaJPEG {
		return invalidChat("message %d: an image is png or jpeg", n)
	}
	raw, err := base64.StdEncoding.DecodeString(p.Data)
	if err != nil || len(raw) == 0 {
		return invalidChat("message %d: an image needs its data as base64", n)
	}
	if len(raw) > maxImageBytes {
		return invalidChat("message %d: an image is at most 1.5 MiB", n)
	}
	return nil
}

func validPictures(messages []ChatMessage) error {
	count := 0
	for _, m := range messages {
		for _, p := range m.Parts {
			if isPicture(p) {
				count++
			}
		}
	}
	if count > maxChatImages {
		return invalidChat("at most %d images in one call", maxChatImages)
	}
	return nil
}

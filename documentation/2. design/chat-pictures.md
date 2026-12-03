# Pictures in a chat message

A chat message keeps `content` as text and may also carry `parts`. A part is `{type, text, media_type, data}`.

| type | fields | rule |
|---|---|---|
| `text` | `text` | not blank; counts toward the 1 MiB size of the conversation |
| `image` | `media_type`, `data` | `image/png` or `image/jpeg`; `data` is standard base64; at most 1.5 MiB decoded |

Only a user message carries parts. A user message needs `content` or at least one part. A call takes at most 6 images in all, counted across its messages. Image bytes do not count toward the 1 MiB text size.

## Encoding

The account's provider decides, so both encodings exist (`chat_parts.go`). `content`, when not blank, is written first as a text block, then each part in order.

| Provider | Image | Text |
|---|---|---|
| `openai_compatible` | `{"type":"image_url","image_url":{"url":"data:<media_type>;base64,<data>"}}` | `{"type":"text","text":...}` |
| `anthropic` | `{"type":"image","source":{"type":"base64","media_type":...,"data":...}}` | `{"type":"text","text":...}` |

A message with no parts is written exactly as before: `content` as one string.

## Refusals

A call that breaks a rule is refused before anything leaves and before a limit is counted, with `invalid chat request` and one sentence naming the message. The operation `chat_account` (tool `ai_chat_account`) takes the same field.

The module does not read the picture. Prompt, parsing and the choice of a model that can see are the caller's.

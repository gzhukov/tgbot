package mattermost

import (
	"bytes"
	"encoding/json"
	"text/template"

	"github.com/mattermost/mattermost-server/v6/model"
)

func AttachmentButtonResolve(callback_url string, message_id string, state string) (model.SlackAttachment, error) {
	resolveButtonJsonTemplate := `
	{
	  "text": "Press button **Resolve** for resolve this thread.",
	  "actions": [
		{
		  "id": "resove",
		  "name": "Resolve",
		  "integration": {
			"url": "{{.CallbackURL}}",
			"context": {
			  "message_id": "{{.MessageID}}",
			  "state": "{{.State}}"
			}
		  }
		}
	  ]
	}
	`

	data := struct {
		CallbackURL string
		MessageID string
		State  string
	}{
		CallbackURL: callback_url,
		MessageID: message_id,
		State:  state,
	}

	// Создаем шаблон
	tmpl, err := template.New("resolveButton").Parse(resolveButtonJsonTemplate)
	if err != nil {
		panic(err)
	}

	// Буфер для сохранения результата
	var buf bytes.Buffer

	// Выполняем шаблон с данными
	err = tmpl.Execute(&buf, data)
	if err != nil {
		panic(err)
	}

	// Получаем результат как строку
	result := buf.String()

	attachment := model.SlackAttachment{}
	err = json.Unmarshal([]byte(result), &attachment)
	return attachment, err
}
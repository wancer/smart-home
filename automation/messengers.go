package automation

// Messengers delivers every notification to each of its messengers (history, Telegram, push).
type Messengers []Messenger

func (m Messengers) Notify(text string) {
	for _, out := range m {
		out.Notify(text)
	}
}

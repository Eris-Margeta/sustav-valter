package providers

// FunctionCall definira strukturu kada AI želi pozvati alat
type FunctionCall struct {
	Name string
	Args map[string]interface{}
}

// Part je dio odgovora (može biti tekst ili poziv funkcije)
type Part struct {
	Text         string
	FunctionCall *FunctionCall
}

// GenerateContentResponse je standardizirani odgovor od bilo kojeg AI-a
type GenerateContentResponse struct {
	Parts []Part
}

// Text vraća samo tekstualni dio odgovora
func (r *GenerateContentResponse) Text() string {
	var result string
	for _, part := range r.Parts {
		if part.Text != "" {
			result += part.Text
		}
	}
	return result
}

// Provider je sučelje koje moraju zadovoljiti Gemini i OpenRouter
type Provider interface {
	GenerateContent(prompt string, tools any) (*GenerateContentResponse, error)
}

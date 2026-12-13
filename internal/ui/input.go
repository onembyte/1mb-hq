package ui

import tea "charm.land/bubbletea/v2"

// answerInput holds one line of text while the answer bar has focus.
type answerInput struct {
	value  []rune
	cursor int
}

func (i answerInput) Value() string { return string(i.value) }
func (i answerInput) View() string {
	return string(i.value[:i.cursor]) + "|" + string(i.value[i.cursor:])
}
func (i *answerInput) Focus() tea.Cmd { return nil }
func (i *answerInput) Blur()          {}
func (i *answerInput) SetValue(value string) {
	i.value = []rune(value)
	i.cursor = len(i.value)
}

func (i answerInput) Update(msg tea.KeyPressMsg) (answerInput, tea.Cmd) {
	switch msg.String() {
	case "backspace", "ctrl+h":
		if i.cursor > 0 {
			i.value = append(i.value[:i.cursor-1], i.value[i.cursor:]...)
			i.cursor--
		}
	case "delete":
		if i.cursor < len(i.value) {
			i.value = append(i.value[:i.cursor], i.value[i.cursor+1:]...)
		}
	case "left":
		if i.cursor > 0 {
			i.cursor--
		}
	case "right":
		if i.cursor < len(i.value) {
			i.cursor++
		}
	case "home", "ctrl+a":
		i.cursor = 0
	case "end", "ctrl+e":
		i.cursor = len(i.value)
	default:
		for _, r := range msg.Text {
			if len(i.value) >= 2000 {
				break
			}
			if r < 32 || r == 127 {
				continue
			}
			i.value = append(i.value[:i.cursor], append([]rune{r}, i.value[i.cursor:]...)...)
			i.cursor++
		}
	}
	return i, nil
}

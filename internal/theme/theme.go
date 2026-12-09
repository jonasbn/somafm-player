package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

type Theme struct {
	Name       string
	Background color.Color
	Foreground color.Color
	Accent     color.Color
	Border     color.Color
	Muted      color.Color
	Hot        color.Color
}

var Order = []string{
	"Nord",
	"Dracula",
	"Gruvbox",
	"Tokyo Night",
	"Solarized Dark",
	"Solarized Light",
}

var themes = map[string]Theme{
	"Nord":            {Name: "Nord", Background: lipgloss.Color("#2E3440"), Foreground: lipgloss.Color("#D8DEE9"), Accent: lipgloss.Color("#88C0D0"), Border: lipgloss.Color("#4C566A"), Muted: lipgloss.Color("#4C566A"), Hot: lipgloss.Color("#BF616A")},
	"Dracula":         {Name: "Dracula", Background: lipgloss.Color("#282A36"), Foreground: lipgloss.Color("#F8F8F2"), Accent: lipgloss.Color("#BD93F9"), Border: lipgloss.Color("#44475A"), Muted: lipgloss.Color("#6272A4"), Hot: lipgloss.Color("#FF5555")},
	"Gruvbox":         {Name: "Gruvbox", Background: lipgloss.Color("#282828"), Foreground: lipgloss.Color("#EBDBB2"), Accent: lipgloss.Color("#FE8019"), Border: lipgloss.Color("#504945"), Muted: lipgloss.Color("#928374"), Hot: lipgloss.Color("#FB4934")},
	"Tokyo Night":     {Name: "Tokyo Night", Background: lipgloss.Color("#1A1B26"), Foreground: lipgloss.Color("#C0CAF5"), Accent: lipgloss.Color("#7AA2F7"), Border: lipgloss.Color("#3B4261"), Muted: lipgloss.Color("#565F89"), Hot: lipgloss.Color("#F7768E")},
	"Solarized Dark":  {Name: "Solarized Dark", Background: lipgloss.Color("#002B36"), Foreground: lipgloss.Color("#839496"), Accent: lipgloss.Color("#268BD2"), Border: lipgloss.Color("#073642"), Muted: lipgloss.Color("#586E75"), Hot: lipgloss.Color("#DC322F")},
	"Solarized Light": {Name: "Solarized Light", Background: lipgloss.Color("#FDF6E3"), Foreground: lipgloss.Color("#657B83"), Accent: lipgloss.Color("#268BD2"), Border: lipgloss.Color("#EEE8D5"), Muted: lipgloss.Color("#93A1A1"), Hot: lipgloss.Color("#DC322F")},
}

func Get(name string) Theme {
	if t, ok := themes[name]; ok {
		return t
	}
	return themes["Nord"]
}

func Next(name string) string {
	for i, n := range Order {
		if n == name {
			return Order[(i+1)%len(Order)]
		}
	}
	return Order[0]
}

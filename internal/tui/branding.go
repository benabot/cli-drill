package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const homeASCIILogo = `   ________    _________ ___  __________
  / ____/ /   /  _/ ___//   |/_  __/  _/
 / /   / /    / / \__ \/ /| | / /  / /
/ /___/ /____/ / ___/ / ___ |/ / _/ /
\____/_____/___//____/_/  |_/_/ /___/`

const (
	brandSlogan     = "Make your terminal second nature."
	compactLogo     = "> CLISATI_"
	spectrumColumns = 42
	logoColumns     = 40
)

var brandSpectrum = [...]struct {
	lightRGB, darkRGB                  ansi.TrueColor
	light256, dark256, light16, dark16 string
}{
	{0x0E7490, 0x22D3EE, "30", "45", "6", "14"},
	{0x087E97, 0x67E8F9, "31", "123", "4", "6"},
	{0x047857, 0x6EE7B7, "29", "121", "2", "10"},
	{0x0F766E, 0x2DD4BF, "30", "44", "6", "6"},
	{0x4F46E5, 0x818CF8, "61", "105", "4", "12"},
	{0x9333EA, 0xC084FC, "91", "177", "5", "13"},
	{0xA21CAF, 0xE879F9, "127", "213", "5", "13"},
}

type homeBrand struct {
	banner  string
	compact string
}

func newHomeBrand(renderer *lipgloss.Renderer, lightBackground bool) homeBrand {
	var palette [len(brandSpectrum)]lipgloss.Style
	profile := renderer.ColorProfile().Name()
	for i, color := range brandSpectrum {
		style := renderer.NewStyle()
		switch profile {
		case "TrueColor":
			// Use integer RGB for the foreground. Lip Gloss v1's formatter can
			// round a channel down (45 becomes 44 in #2DD4BF).
			rgb := color.darkRGB
			if lightBackground {
				rgb = color.lightRGB
			}
			foreground := ansi.Style{}.ForegroundColor(rgb)
			style = style.Transform(foreground.Styled)
		case "ANSI256":
			style = style.Foreground(lipgloss.AdaptiveColor{Light: color.light256, Dark: color.dark256})
		case "ANSI":
			style = style.Foreground(lipgloss.AdaptiveColor{Light: color.light16, Dark: color.dark16})
		}
		palette[i] = style
	}
	chevron := palette[2].Render(">")
	cursor := palette[6].Render("_")
	var banner strings.Builder
	for _, line := range strings.Split(homeASCIILogo, "\n") {
		// The approved formula gives runs of six columns, including spaces.
		const run = spectrumColumns / len(brandSpectrum)
		for column := 0; column < len(line); column += run {
			index := min(column*len(brandSpectrum)/spectrumColumns, len(brandSpectrum)-1)
			banner.WriteString(palette[index].Bold(true).Render(line[column:min(column+run, len(line))]))
		}
		banner.WriteByte('\n')
	}
	// An unstyled slogan inherits the terminal's foreground on either theme.
	banner.WriteString("\n" + chevron + " " + brandSlogan + " " + cursor)
	return homeBrand{
		banner:  banner.String(),
		compact: chevron + " " + renderer.NewStyle().Bold(true).Render("CLISATI") + cursor,
	}
}

func (m model) homeHeader() string {
	width, rows := m.contentWidth(), m.homeRows()
	var header string
	switch {
	case width >= logoColumns && rows >= 16:
		header = m.brand.banner
	case width >= len(compactLogo) && rows >= 7:
		header = m.brand.compact
		if width >= len(brandSlogan) && rows >= 9 {
			header += "\n" + brandSlogan
		}
	default:
		return ""
	}
	if m.height == 0 || m.height >= 20 {
		header += "\n" + m.separator()
	}
	return header
}

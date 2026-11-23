//go:build !wasm

package ui

import (
	"webtyp.com/css"
	"webtyp.com/widget/style"
)

// RenderCSS es la hoja del alta rápida: un campo por fila con su etiqueta arriba (ui-consistency), el rechazo del
// servidor en color de peligro y el botón de guardar como acción principal.
func (p *ProfessionalForm) RenderCSS() *css.Stylesheet {
	return style.For(p).
		Root(style.Stack(style.Space3)).
		Part(PartField, style.Stack(style.Space1), style.FontSize(style.TextSm)).
		Part(PartInput, style.As(style.Field), style.ControlBox(), style.PadInline(style.Space2), style.Round(style.RadiusMd)).
		Part(PartMessage, style.Glyph(style.Danger), style.FontSize(style.TextSm)).
		Part(PartSubmit, style.Button(style.Primary)).
		Stylesheet()
}

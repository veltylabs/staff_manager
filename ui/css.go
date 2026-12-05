//go:build !wasm

package ui

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS es la hoja del alta rápida: un campo por fila con su etiqueta arriba (ui-consistency), el rechazo del
// servidor en color de peligro y el botón de guardar como acción principal.
func (p *ProfessionalForm) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(p).
		Root(widgetstyle.Stack(widgetstyle.Space3)).
		Part(PartField, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartInput, widgetstyle.As(widgetstyle.Field), widgetstyle.ControlBox(), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(PartMessage, widgetstyle.Glyph(widgetstyle.Danger), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartSubmit, widgetstyle.Button(widgetstyle.Primary)).
		Stylesheet()
}

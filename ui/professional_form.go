package ui

import (
	staffmanager "github.com/veltylabs/staff_manager"
	"webtyp.com/crud"
	. "webtyp.com/dom"
	h "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// NameProfessionalForm es la identidad del alta rápida de profesionales (clases professional-form__*).
const NameProfessionalForm = widget.Name("professional-form")

// Partes del alta rápida.
const (
	PartField   = widget.Part("field")   // una etiqueta con su campo debajo
	PartInput   = widget.Part("input")   // el campo
	PartMessage = widget.Part("message") // el rechazo del servidor (RUT inválido o repetido)
	PartSubmit  = widget.Part("submit")  // guardar
)

var (
	clsField   = NameProfessionalForm.Class(PartField)
	clsInput   = NameProfessionalForm.Class(PartInput)
	clsMessage = NameProfessionalForm.Class(PartMessage)
	clsSubmit  = NameProfessionalForm.Class(PartSubmit)
)

// Textos del alta rápida (claves en inglés, traducidas en lang.json).
const (
	textAddProfessional lang.Text = "Add professional"
	textRut             lang.Text = "Rut"
	textName            lang.Text = "Name"
	textSpecialty       lang.Text = "Specialty"
)

// ProfessionalForm es el alta de un profesional desde otra pantalla (el mapa de ocupación de room_layout) por la misma
// operación de «Personal», así que valen las mismas reglas: RUT válido y único, y su cuenta de entrada. La app la
// entrega a quien la pide; este módulo no conoce esa pantalla.
//
// Ejemplo: roomsui.Screens(d, roomsui.Steps{NewOccupant: staffui.NewProfessionalForm(d)})
type ProfessionalForm struct {
	caller router.Caller
}

func (p *ProfessionalForm) WidgetName() widget.Name { return NameProfessionalForm }
func (p *ProfessionalForm) WidgetKind() widget.Kind { return widget.Form }

// NewProfessionalForm arma el alta rápida de profesionales sobre las operaciones del módulo.
func NewProfessionalForm(d view.BrowserDeps) *ProfessionalForm {
	return &ProfessionalForm{caller: d.Caller}
}

// Render devuelve el formulario; saved se llama con el id y el nombre del profesional guardado. Un rechazo (RUT
// inválido o repetido) se muestra en el mismo formulario.
func (p *ProfessionalForm) Render(saved func(id, name string)) *Element {
	rut, name, specialty, errMsg := NewString(""), NewString(""), NewString(""), NewString("")
	submit := func() {
		rec := &staffmanager.StaffMember{Rut: rut.Get(), Name: name.Get(), Specialty: specialty.Get(), IsActive: true}
		var created staffmanager.StaffMemberList
		op := router.Operation{Module: staffmanager.ModelName, Entity: staffmanager.StaffMemberModel.Name, Action: model.Create}
		p.caller.Call(op, &crud.CreateArgs{Records: []model.Model{rec}}, &created, func(err error) {
			if err != nil {
				errMsg.Set(err.Error())
				return
			}
			errMsg.Set("")
			if len(created) > 0 && created[0] != nil {
				saved(created[0].Id, created[0].Name)
			}
		})
	}
	return h.Div().Class(NameProfessionalForm.Root().String()).Child(
		h.P().Class(clsMessage.String()).Attr("role", "alert").BindText(errMsg),
		field(textRut, staffmanager.StaffMember_.Rut, rut),
		field(textName, staffmanager.StaffMember_.Name, name),
		field(textSpecialty, staffmanager.StaffMember_.Specialty, specialty),
		h.Button().Class(clsSubmit.String()).Attr("type", "button").Attr("name", buttonAddProfessional).Text(lang.Translate(textAddProfessional).String()).
			OnClick(func(Event) { submit() }),
	)
}

// buttonAddProfessional es el nombre del botón de guardar: lo usa quien lo toca en una prueba de punta a punta.
const buttonAddProfessional = "staff-add-professional"

func field(label lang.Text, name string, value *SignalString) *Element {
	return h.Label().Class(clsField.String()).Text(lang.Translate(label).String()).
		Child(h.Input("text").Class(clsInput.String()).Attr("name", name).Bind(value))
}

//go:build !wasm

// Package stories trae lo que las historias de usuario de otros dominios necesitan de staff_manager, hecho por su
// propia pantalla, como lo haría el administrador. Corre con webtyp.com/apptest.
package stories

import (
	staffmanager "github.com/veltylabs/staff_manager"
	"github.com/veltylabs/staff_manager/ui"
	"webtyp.com/apptest"
	"webtyp.com/widget"
)

// crudToggle es el botón «+» de la lista (layout/crudview): abre una ficha nueva.
const crudToggle = "cv-crudtoggle"

// AddProfessional agrega un profesional en «Personal» con su RUT y su nombre, sin rol de permisos, desde la sesión
// del administrador, y espera a verlo en la lista.
func AddProfessional(admin *apptest.Session, rut, name string) {
	admin.OpenScreen(ui.ID)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open) // la ficha nueva ya está dibujada
	admin.FillField(staffmanager.StaffMember_.Rut, rut)
	admin.FillField(staffmanager.StaffMember_.Name, name)
	admin.ExpectPageText(name)
}

//go:build !wasm

package stories

import "webtyp.com/apptest"

// CreateProfessionalAppearsInBooking: un profesional creado con especialidad y habilitado para un servicio aparece para elegir en la reserva.
var CreateProfessionalAppearsInBooking = apptest.Story[Given]{
	ID:   "H-STAFF-01",
	Says: "Se crea un profesional con especialidad y aparece para elegir en la reserva",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		g.AddSpecialty(admin, "md", "Medicina general")
		g.AddService(admin, "MD001", "Consulta médica", "25000")
		AddProfessionalWithSpecialty(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
		g.EnableForStaff(admin, "30")

		g.OpenBooking(admin)
		g.PickSpecialty(admin, "Medicina general")
		g.PickServiceChip(admin, "Consulta médica")
		admin.ExpectPageText("Dra. Ana Rojas")
	},
}

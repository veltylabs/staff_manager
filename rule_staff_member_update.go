package staffmanager

import "webtyp.com/crud"

// Update guarda el cambio; si cambia «Activo», la cuenta de entrada del profesional lo sigue (syncSignIn): quien deja de
// estar activo pierde su sesión abierta y no puede volver a entrar (SECURITY A2, H-ACCESS-04).
func (next *StaffMember) Update(a crud.CurrentUser, tx crud.Tx, old *StaffMember, fields []string, m *Module) (crud.RuleAnswer, error) {
	if err := checkStaffChange(tx, m, old, next, fields); err != nil {
		return crud.RuleAnswer{}, err
	}
	for _, f := range fields {
		if f == StaffMember_.IsActive && next.IsActive != old.IsActive {
			if err := m.syncSignIn(old.UserId, next.IsActive); err != nil {
				return crud.RuleAnswer{}, err
			}
		}
	}
	return crud.ApplyAndPublish(), nil
}

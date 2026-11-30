package staffmanager

import "webtyp.com/crud"
import "webtyp.com/model"
import "webtyp.com/storage"

// Create guarda al profesional con su propia cuenta de entrada: la que su RUT ya tiene, o una nueva (Deps.Accounts).
// Antes tomaba la cuenta de quien lo creaba (el administrador), así que el profesional nunca podía entrar (P11, H-ACCESS-03).
func (p *StaffMember) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	p.TenantId = m.tenantID
	if err := checkStaffChange(tx, m, nil, p, nil); err != nil {
		return crud.RuleAnswer{}, err
	}
	if err := m.giveSignIn(p); err != nil {
		return crud.RuleAnswer{}, err
	}
	if !p.IsActive {
		if err := m.syncSignIn(p.UserId, false); err != nil {
			return crud.RuleAnswer{}, err
		}
	}
	return crud.ApplyAndPublish(), nil
}

// syncSignIn deja la cuenta de entrada como dice «Activo»: inactivo → sus sesiones se cierran y no puede entrar;
// activo → puede entrar de nuevo. Sin Deps.Accounts o sin cuenta no hay nada que cambiar.
func (m *Module) syncSignIn(userID string, active bool) error {
	if m.accounts == nil || userID == "" {
		return nil
	}
	if active {
		return m.accounts.ResumeSignIn(userID)
	}
	return m.accounts.SuspendSignIn(userID)
}

// giveSignIn pone en p la cuenta de entrada de su RUT. Sin Deps.Accounts la app no da acceso a su personal y el
// profesional queda sin cuenta: es la decisión de la app, no un error.
func (m *Module) giveSignIn(p *StaffMember) error {
	if m.accounts == nil || p.UserId != "" {
		return nil
	}
	userID, err := m.accounts.GiveSignIn(p.Rut, p.Name)
	if err != nil {
		return err
	}
	p.UserId = userID
	return nil
}
func checkStaffChange(tx crud.Tx, m *Module, old, next *StaffMember, fields []string) error {
	hasRut := false
	if fields == nil {
		hasRut = true
	} else {
		for _, f := range fields {
			if f == "rut" {
				hasRut = true
				break
			}
		}
	}
	if hasRut {
		normalized, err := m.validateRUT(next.Rut)
		if err != nil {
			return err
		}
		next.Rut = normalized
		var out []StaffMember
		conds := []storage.Condition{storage.Eq("rut", next.Rut)}
		if old != nil {
			conds = append(conds, storage.Neq("id", old.Id))
		}
		tx.ReadAll(func() model.Model { return &StaffMember{} }, crud.Query{Conditions: conds}, func(mod model.Model) { out = append(out, *(mod.(*StaffMember))) })
		if len(out) > 0 {
			return model.Invalid("conflict")
		}
	}
	return nil
}

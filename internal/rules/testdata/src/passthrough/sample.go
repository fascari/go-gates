package passthrough

import "strings"

type (
	store struct{}

	service struct {
		store store
	}
)

const byMember = "member_id = ?"

func (s store) save(id string) error {
	if id == "" {
		return nil
	}
	return s.list(byMember, id)
}

func (s store) list(query, id string) error {
	_ = query + id
	return nil
}

func (s service) keep(id string) error { // want "function with one caller that only forwards"
	return s.store.save(id)
}

func trimmed(id string) string { // want "function with one caller that only forwards"
	return strings.TrimSpace(id)
}

func (s service) listByMember(id string) error {
	return s.store.list(byMember, id)
}

func shared(id string) string {
	return strings.ToUpper(id)
}

func asValue(id string) string {
	return strings.ToLower(id)
}

func (s service) Place(id string) error {
	normalize := asValue
	if err := s.keep(trimmed(normalize(id))); err != nil {
		return err
	}
	return s.listByMember(shared(shared(id)))
}

func (s service) Exported(id string) error {
	return s.store.save(id)
}

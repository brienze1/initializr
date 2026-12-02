package entity

type RemoteRepository struct {
	FullName string
	URL      string
	CloneURL string
}

func (r RemoteRepository) IsCreated() bool {
	return r.FullName != ""
}

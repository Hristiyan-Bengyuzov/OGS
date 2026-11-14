package publisher

import "ogs/internal/platform/crud"

type Repository interface {
	crud.Repository[Publisher]
}

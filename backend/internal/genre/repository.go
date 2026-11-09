package genre

import "ogs/internal/platform/crud"

type Repository interface {
	crud.Repository[Genre]
}

package renew

import (
	_ "domainimport/layout/internal/app/catalog/domain" // want "a domain imports another domain"
	_ "domainimport/layout/internal/app/loan/domain"
)

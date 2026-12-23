package loan

import (
	_ "domainimport/listed/internal/catalog" // want "a domain imports another domain"
	_ "domainimport/listed/internal/clock"
	_ "domainimport/listed/internal/loan/fee"
)

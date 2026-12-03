package collector

import "errors"

// ErrEmtyCard означает, что коллектор вызван без карточек.
var ErrEmtyCard = errors.New("empty card")

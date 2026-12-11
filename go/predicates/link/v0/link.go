/*
Validator APIs for Link v0.3 protos.
*/
package v0

import (
	"errors"
	"fmt"
)

const (
	PredicateTypeUri = "https://in-toto.io/attestation/link/v0.3"
	PredicateVersion = "v0.3"
)

var (
	ErrNameRequired           = errors.New("link.name required")
	ErrMaterialNil            = errors.New("link.materials entry is nil")
	ErrMaterialNameRequired   = errors.New("link.materials entry name required")
	ErrMaterialDigestRequired = errors.New("link.materials entry digest required")
	ErrDuplicateMaterialName  = errors.New("link.materials entry name must be unique")
)

func (l *Link) Validate() error {
	if l.GetName() == "" {
		return ErrNameRequired
	}

	materials := l.GetMaterials()
	seen := make(map[string]struct{}, len(materials))
	for i, rd := range materials {
		if rd == nil {
			return fmt.Errorf("invalid link.materials[%d]: %w", i, ErrMaterialNil)
		}
		if err := rd.Validate(); err != nil {
			return fmt.Errorf("invalid link.materials[%d]: %w", i, err)
		}
		if rd.GetName() == "" {
			return fmt.Errorf("invalid link.materials[%d]: %w", i, ErrMaterialNameRequired)
		}
		if len(rd.GetDigest()) == 0 {
			return fmt.Errorf("invalid link.materials[%d]: %w", i, ErrMaterialDigestRequired)
		}
		if _, dup := seen[rd.GetName()]; dup {
			return fmt.Errorf("invalid link.materials[%d] (%q): %w", i, rd.GetName(), ErrDuplicateMaterialName)
		}
		seen[rd.GetName()] = struct{}{}
	}

	return nil
}

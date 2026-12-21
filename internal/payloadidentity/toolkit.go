package payloadidentity

import (
	"crypto/sha256"
	"errors"
	"sync"
)

var (
	errToolkitExpired = errors.New("toolkit_resources_expired")

	pdfToolkitNames = [...]string{
		"templates/default.tex",
		"filters/inline-code-breaks.lua",
		"filters/heading-page-break.lua",
	}
)

// ToolkitResources is a borrowed capability for the minimal PDF toolkit.
// Copies share the same lifetime; the zero value grants no access.
type ToolkitResources struct{ state *toolkitState }

type toolkitState struct {
	mu         sync.Mutex
	root       string
	cleanup    func() error
	releaseErr error
}

// QualifyToolkitResources materializes only the default PDF template and two
// always-on filters, after checking the whole archive against an independently
// trusted expected digest. Do not mutate the archive during this call.
//
// The maintainer-operated environment independently provisions and exclusively
// assigns a fresh root per execution on ownership-enforcing local APFS on macOS
// ARM64. Supply its absolute physical path (without aliases) and existing empty
// templates and filters directories. All three must be owned by the effective
// user, mode 0700 and ACL-free. The executor keeps ancestors, mounts and the
// borrowed tree stable and restricts all consumers and descendants to read-only
// use. No borrowed directories are created or removed. There is no protection
// against hostile same-user, privileged or mount mutation, or cleanup guarantee
// on process death. Never automatically reuse a failed workspace; retire it if
// cleanup could not verify its entries.
//
// Keep the returned release function with the executor and call it only when
// all consumers, including descendants, have finished. Neither callback return,
// direct-child exit nor cancellation releases the resources. Release is
// idempotent and invalidates every copy even if cleanup reports an error.
func QualifyToolkitResources(borrowedRoot string, archive []byte, expected [sha256.Size]byte) (ToolkitResources, func() error, error) {
	var contents [len(pdfToolkitNames)][]byte
	if _, err := inspect(archive, expected, func(name string, data []byte) {
		for i, required := range pdfToolkitNames {
			if name == required {
				contents[i] = data
				break
			}
		}
	}); err != nil {
		return ToolkitResources{}, nil, err
	}
	for _, data := range contents {
		if data == nil { // An empty regular member still has a slice into the archive.
			return ToolkitResources{}, nil, invalid
		}
	}

	root, cleanup, err := materializeToolkit(borrowedRoot, contents)
	if err != nil {
		return ToolkitResources{}, nil, err
	}
	state := &toolkitState{root: root, cleanup: cleanup}
	return ToolkitResources{state}, state.release, nil
}

// Root supplies the absolute toolkit path only while qualified. A retained
// path or derived argument is not authority and must not be used after release.
func (v ToolkitResources) Root() (string, error) {
	if v.state == nil {
		return "", errToolkitExpired
	}
	v.state.mu.Lock()
	defer v.state.mu.Unlock()
	if v.state.root == "" {
		return "", errToolkitExpired
	}
	return v.state.root, nil
}

func (s *toolkitState) release() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.root != "" {
		s.root = ""
		s.releaseErr = s.cleanup()
		s.cleanup = nil
	}
	return s.releaseErr
}

package material

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

// LoadFile reads an assessment file from disk and parses it.
func LoadFile(path string) (Input, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Input{}, fmt.Errorf("read %s: %w", path, err)
	}
	in, err := Parse(data)
	if err != nil {
		return Input{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return in, nil
}

// Parse decodes one assessment from raw JSON bytes. Unknown fields are
// rejected and every required field must be present, so a malformed
// file fails loudly instead of being silently treated as a zero input.
func Parse(data []byte) (Input, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return Input{}, ErrNoData
	}

	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return Input{}, fmt.Errorf("not valid JSON: %w", err)
	}
	if err := rejectUnknownFields(root, rootFields); err != nil {
		return Input{}, err
	}

	if _, ok := root["crack"]; !ok {
		return Input{}, ErrMissingCrack
	}
	if _, ok := root["loading"]; !ok {
		return Input{}, ErrMissingLoading
	}
	if _, ok := root["kic"]; !ok {
		return Input{}, ErrMissingKIC
	}

	crackRaw, err := objectAt(root, "crack")
	if err != nil {
		return Input{}, err
	}
	if err := rejectUnknownFields(crackRaw, crackFields); err != nil {
		return Input{}, err
	}
	if _, ok := crackRaw["type"]; !ok {
		return Input{}, ErrMissingCrackType
	}
	if _, ok := crackRaw["a"]; !ok {
		return Input{}, ErrMissingCrackLength
	}

	loadingRaw, err := objectAt(root, "loading")
	if err != nil {
		return Input{}, err
	}
	if err := rejectUnknownFields(loadingRaw, loadingFields); err != nil {
		return Input{}, err
	}
	if _, ok := loadingRaw["sigma"]; !ok {
		return Input{}, ErrMissingStress
	}

	if raw, ok := root["plane_strain"]; ok {
		psMap, err := objectAt(map[string]json.RawMessage{"plane_strain": raw}, "plane_strain")
		if err != nil {
			return Input{}, err
		}
		if err := rejectUnknownFields(psMap, planeStrainFields); err != nil {
			return Input{}, err
		}
	}

	var in Input
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&in); err != nil {
		return Input{}, fmt.Errorf("decode input: %w", err)
	}

	if _, given := crackRaw["y"]; !given {
		defaultY, err := DefaultGeometryFactor(in.Crack.Type)
		if err != nil {
			return Input{}, err
		}
		in.Crack.Y = defaultY
	}

	return in, nil
}

var (
	rootFields        = map[string]bool{"name": true, "crack": true, "loading": true, "kic": true, "plane_strain": true}
	crackFields       = map[string]bool{"type": true, "a": true, "width": true, "y": true}
	loadingFields     = map[string]bool{"sigma": true}
	planeStrainFields = map[string]bool{"thickness": true, "sigma_ys": true}
)

// objectAt extracts the named member of m as a string-keyed object and
// errors out when the member is missing or not an object.
func objectAt(m map[string]json.RawMessage, name string) (map[string]json.RawMessage, error) {
	raw, ok := m[name]
	if !ok {
		return nil, fmt.Errorf("missing required field %q", name)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("field %q must be a JSON object: %w", name, err)
	}
	return out, nil
}

// rejectUnknownFields errors on the first key of m that is not listed
// in known.
func rejectUnknownFields(m map[string]json.RawMessage, known map[string]bool) error {
	for key := range m {
		if !known[key] {
			return fmt.Errorf("unknown field %q", key)
		}
	}
	return nil
}

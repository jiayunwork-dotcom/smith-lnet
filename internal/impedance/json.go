package impedance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

type Document struct {
	Name      string   `json:"name,omitempty"`
	Z0        *float64 `json:"z0,omitempty"`
	F         *float64 `json:"f,omitempty"`
	Zs        *Rect    `json:"zs,omitempty"`
	ZL        *Rect    `json:"zl,omitempty"`
	Topology  string   `json:"topology,omitempty"`
	Tolerance float64  `json:"tolerance,omitempty"`
}

func ParseDocument(data []byte) (Document, error) {
	var doc Document
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return Document{}, fmt.Errorf("impedance: cannot parse input document: %w", err)
	}
	return fillDoc(doc), nil
}

func (d Document) Spec() (Spec, error) {
	if d.Zs == nil {
		return Spec{}, fmt.Errorf("impedance: field %q is required", "zs")
	}
	if d.ZL == nil {
		return Spec{}, fmt.Errorf("impedance: field %q is required", "zl")
	}
	if d.F == nil {
		return Spec{}, fmt.Errorf("impedance: field %q is required", "f")
	}
	sp := Spec{
		Name:      d.Name,
		F:         *d.F,
		Zs:        *d.Zs,
		ZL:        *d.ZL,
		Topology:  d.Topology,
		Tolerance: d.Tolerance,
	}
	if d.Z0 != nil {
		sp.Z0 = *d.Z0
	}
	sp = sp.WithDefaults()
	if err := sp.Validate(); err != nil {
		return Spec{}, err
	}
	return sp, nil
}

func LoadBytes(data []byte) (Spec, error) {
	doc, err := ParseDocument(data)
	if err != nil {
		return Spec{}, err
	}
	return doc.Spec()
}

func LoadFile(path string) (Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Spec{}, fmt.Errorf("impedance: read %s: %w", path, err)
	}
	return LoadBytes(data)
}

type GammaRequest struct {
	ZL *Rect    `json:"zl,omitempty"`
	Z0 *float64 `json:"z0,omitempty"`
}

func ParseGammaRequest(data []byte) (complex128, float64, error) {
	var req GammaRequest
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return 0, 0, fmt.Errorf("impedance: cannot parse gamma request: %w", err)
	}
	if req.ZL == nil {
		return 0, 0, fmt.Errorf("impedance: field %q is required", "zl")
	}
	z0 := DefaultZ0
	if req.Z0 != nil {
		z0 = *req.Z0
	}
	if err := ValidateReference(z0); err != nil {
		return 0, 0, err
	}
	if !req.ZL.Finite() {
		return 0, 0, errNotFinite("ZL")
	}
	return req.ZL.Complex(), z0, nil
}

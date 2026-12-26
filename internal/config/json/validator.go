// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package json

import (
	"cmp"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"github.com/bl4ko/k9s/internal/slogs"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"go.yaml.in/yaml/v3"
)

const (
	// AliasesSchema describes aliases schema.
	AliasesSchema = "aliases.json"

	// ViewsSchema describes views schema.
	ViewsSchema = "views.json"

	// HotkeysSchema describes hotkeys schema.
	HotkeysSchema = "hotkeys.json"

	// K9sSchema describes k9s config schema.
	K9sSchema = "k9s.json"

	// ContextSchema describes context config schema.
	ContextSchema = "context.json"

	// SkinSchema describes skin config schema.
	SkinSchema = "skin.json"

	// JumpsSchema describes jumps config schema.
	JumpsSchema = "jumps.json"
)

var (
	//go:embed schemas/aliases.json
	aliasSchema string

	//go:embed schemas/views.json
	viewsSchema string

	//go:embed schemas/k9s.json
	k9sSchema string

	//go:embed schemas/context.json
	contextSchema string

	//go:embed schemas/hotkeys.json
	hotkeysSchema string

	//go:embed schemas/skin.json
	skinSchema string

	//go:embed schemas/jumps.json
	jumpsSchema string
)

type schemaEntry struct {
	src  string
	once sync.Once
	sch  *jsonschema.Schema
	err  error
}

// Validator tracks schemas validation.
type Validator struct {
	schemas map[string]*schemaEntry
}

// NewValidator returns a new instance.
func NewValidator() *Validator {
	return &Validator{
		schemas: map[string]*schemaEntry{
			K9sSchema:     {src: k9sSchema},
			ContextSchema: {src: contextSchema},
			AliasesSchema: {src: aliasSchema},
			ViewsSchema:   {src: viewsSchema},
			HotkeysSchema: {src: hotkeysSchema},
			SkinSchema:    {src: skinSchema},
			JumpsSchema:   {src: jumpsSchema},
		},
	}
}

func (v *Validator) schema(k string) (*jsonschema.Schema, error) {
	e, ok := v.schemas[k]
	if !ok {
		return nil, fmt.Errorf("no schema found for: %q", k)
	}
	e.once.Do(func() {
		compiler := jsonschema.NewCompiler()
		doc, err := jsonschema.UnmarshalJSON(strings.NewReader(e.src))
		if err != nil {
			slog.Error("Schema parse failed", slogs.Subsys, "schema", slogs.SchemaFile, k, slogs.Error, err)
			e.err = err
			return
		}
		if err := compiler.AddResource(k, doc); err != nil {
			slog.Error("Schema registration failed", slogs.Subsys, "schema", slogs.SchemaFile, k, slogs.Error, err)
			e.err = err
			return
		}
		sch, err := compiler.Compile(k)
		if err != nil {
			slog.Error("Schema compilation failed", slogs.Subsys, "schema", slogs.SchemaFile, k, slogs.Error, err)
			e.err = err
			return
		}
		e.sch = sch
	})
	if e.err != nil {
		return nil, fmt.Errorf("no schema found for: %q", k)
	}
	return e.sch, nil
}

// Validate runs document thru given schema validation.
func (v *Validator) Validate(k string, bb []byte) error {
	var m any
	if err := yaml.Unmarshal(bb, &m); err != nil {
		return err
	}
	return v.ValidateObj(k, m)
}

func (v *Validator) ValidateObj(k string, o any) error {
	sch, err := v.schema(k)
	if err != nil {
		return err
	}
	err = sch.Validate(o)
	if err == nil {
		return nil
	}
	var ve *jsonschema.ValidationError
	if !errors.As(err, &ve) {
		return err
	}
	var msgs []string
	collectLeafErrors(ve, &msgs)
	slices.SortFunc(msgs, cmp.Compare)
	var errs error
	for _, msg := range msgs {
		errs = errors.Join(errs, errors.New(msg))
	}
	return errs
}

func collectLeafErrors(ve *jsonschema.ValidationError, out *[]string) {
	if len(ve.Causes) == 0 {
		if ap, ok := ve.ErrorKind.(*kind.AdditionalProperties); ok {
			slices.Sort(ap.Properties)
		}
		*out = append(*out, ve.Error())
		return
	}
	for _, c := range ve.Causes {
		collectLeafErrors(c, out)
	}
}

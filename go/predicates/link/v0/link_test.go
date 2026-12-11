/*
Tests for Link v0.3 protos.
*/
package v0

import (
	"errors"
	"testing"

	ita1 "github.com/in-toto/attestation/go/v1"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

const validSha256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func createTestLink(t *testing.T) *Link {
	t.Helper()

	byproducts, err := structpb.NewStruct(map[string]any{"return-value": 0})
	if err != nil {
		t.Fatal(err)
	}
	env, err := structpb.NewStruct(map[string]any{"cwd": "/workspace"})
	if err != nil {
		t.Fatal(err)
	}

	return &Link{
		Name:    "package",
		Command: []string{"tar", "-czf", "foo.tar.gz", "foo.py"},
		Materials: []*ita1.ResourceDescriptor{
			{
				Name:   "foo.py",
				Digest: map[string]string{"sha256": validSha256},
			},
		},
		Byproducts:  byproducts,
		Environment: env,
	}
}

func TestJsonUnmarshalLink(t *testing.T) {
	raw := `{"name":"package","command":["tar","-czf","foo.tar.gz","foo.py"],"materials":[{"name":"foo.py","digest":{"sha256":"` + validSha256 + `"}}],"byproducts":{"return-value":0},"environment":{"cwd":"/workspace"}}`

	got := &Link{}
	err := protojson.Unmarshal([]byte(raw), got)
	assert.NoError(t, err, "error during JSON unmarshalling")

	want := createTestLink(t)
	assert.True(t, proto.Equal(got, want), "protos do not match")
	assert.NoError(t, got.Validate())
}

func TestLinkValidateValid(t *testing.T) {
	tests := map[string]*Link{
		"minimal link with only name": {
			Name: "build",
		},
		"full link with multiple unique materials": {
			Name:    "compile",
			Command: []string{"go", "build", "./..."},
			Materials: []*ita1.ResourceDescriptor{
				{Name: "main.go", Digest: map[string]string{"sha256": validSha256}},
				{Name: "go.mod", Digest: map[string]string{"sha256": validSha256}},
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.NoError(t, tc.Validate())
		})
	}
}

func TestLinkValidateErrors(t *testing.T) {
	tests := map[string]struct {
		link    *Link
		wantErr error
	}{
		"nil link": {
			link:    nil,
			wantErr: ErrNameRequired,
		},
		"missing name": {
			link:    &Link{},
			wantErr: ErrNameRequired,
		},
		"nil material entry": {
			link: &Link{
				Name:      "build",
				Materials: []*ita1.ResourceDescriptor{nil},
			},
			wantErr: ErrMaterialNil,
		},
		"empty material resource descriptor": {
			link: &Link{
				Name:      "build",
				Materials: []*ita1.ResourceDescriptor{{}},
			},
			wantErr: ita1.ErrRDRequiredField,
		},
		"material missing name": {
			link: &Link{
				Name: "build",
				Materials: []*ita1.ResourceDescriptor{
					{Digest: map[string]string{"sha256": validSha256}},
				},
			},
			wantErr: ErrMaterialNameRequired,
		},
		"material missing digest": {
			link: &Link{
				Name: "build",
				Materials: []*ita1.ResourceDescriptor{
					{Name: "foo.py"},
				},
			},
			wantErr: ErrMaterialDigestRequired,
		},
		"material invalid sha256 digest length": {
			link: &Link{
				Name: "build",
				Materials: []*ita1.ResourceDescriptor{
					{Name: "foo.py", Digest: map[string]string{"sha256": "deadbeef"}},
				},
			},
			wantErr: ita1.ErrIncorrectDigestLength,
		},
		"duplicate material name": {
			link: &Link{
				Name: "build",
				Materials: []*ita1.ResourceDescriptor{
					{Name: "foo.py", Digest: map[string]string{"sha256": validSha256}},
					{Name: "foo.py", Digest: map[string]string{"sha256": validSha256}},
				},
			},
			wantErr: ErrDuplicateMaterialName,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := tc.link.Validate()
			assert.Error(t, err)
			assert.True(t, errors.Is(err, tc.wantErr), "expected error %v, got %v", tc.wantErr, err)
		})
	}
}

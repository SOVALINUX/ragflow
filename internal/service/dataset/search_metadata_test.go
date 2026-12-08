//
//  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.

package dataset

import (
	"context"
	"reflect"
	"testing"

	"ragflow/internal/engine/types"
	"ragflow/internal/entity"
	"ragflow/internal/service"
)

// tenantMetadataEngine answers a metadata search with a record per requested
// document, tagged with the tenant whose index was read.
type tenantMetadataEngine struct {
	fakeChatDocEngine
	tenants []string
}

func (e *tenantMetadataEngine) SearchMetadata(_ context.Context, req *types.SearchMetadataRequest) (*types.SearchMetadataResult, error) {
	e.tenants = append(e.tenants, req.TenantID)
	ids, _ := req.Filter["id"].([]string)
	records := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		records = append(records, map[string]interface{}{
			"id": id,
			"meta_fields": map[string]interface{}{
				"source_date": "2026-03-01",
				"doc_type":    "ppt",
				"tenant":      req.TenantID,
			},
		})
	}
	return &types.SearchMetadataResult{MetadataRecords: records}, nil
}

func rawRetrievedChunks() []map[string]interface{} {
	return []map[string]interface{}{
		{"chunk_id": "c1", "doc_id": "d1", "kb_id": "kb-own"},
		{"chunk_id": "c2", "doc_id": "d2", "kb_id": "kb-shared"},
	}
}

func TestEnrichChunksWithDocMetadataSelection(t *testing.T) {
	kbs := []*entity.Knowledgebase{
		{ID: "kb-own", TenantID: "tenant-own"},
		{ID: "kb-shared", TenantID: "tenant-shared"},
	}
	cases := []struct {
		name   string
		fields []string
		want   map[string]interface{} // expected metadata of chunk c1; nil means none attached
	}{
		{"nil fields returns every key", nil, map[string]interface{}{"source_date": "2026-03-01", "doc_type": "ppt", "tenant": "tenant-own"}},
		{"empty fields returns none", []string{}, nil},
		{"allowlist", []string{"source_date"}, map[string]interface{}{"source_date": "2026-03-01"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			eng := &tenantMetadataEngine{}
			chunks := rawRetrievedChunks()

			enrichChunksWithDocMetadata(t.Context(), service.NewMetadataServiceForTest(nil, eng), chunks, kbs, tc.fields)

			got, attached := chunks[0]["document_metadata"]
			if tc.want == nil {
				if attached {
					t.Fatalf("document_metadata = %v, want none", got)
				}
				if len(eng.tenants) != 0 {
					t.Fatalf("metadata index was read (%v) although no key was requested", eng.tenants)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("document_metadata = %v, want %v", got, tc.want)
			}
		})
	}
}

// A team-shared dataset lives in its owner's metadata index, so each dataset's
// documents must be read with that dataset's tenant.
func TestEnrichChunksWithDocMetadataReadsEachDatasetsTenantIndex(t *testing.T) {
	eng := &tenantMetadataEngine{}
	chunks := rawRetrievedChunks()
	kbs := []*entity.Knowledgebase{
		{ID: "kb-own", TenantID: "tenant-own"},
		{ID: "kb-shared", TenantID: "tenant-shared"},
	}

	enrichChunksWithDocMetadata(t.Context(), service.NewMetadataServiceForTest(nil, eng), chunks, kbs, nil)

	for i, wantTenant := range []string{"tenant-own", "tenant-shared"} {
		meta, _ := chunks[i]["document_metadata"].(map[string]interface{})
		if meta["tenant"] != wantTenant {
			t.Errorf("chunk %d metadata read from tenant %v, want %s", i, meta["tenant"], wantTenant)
		}
	}
}

func TestReferenceMetadataRequestResolve(t *testing.T) {
	yes, no := true, false
	empty := []string{}
	list := []string{"source_date"}
	cases := []struct {
		name        string
		req         *service.ReferenceMetadataRequest
		wantInclude bool
		wantFields  []string
	}{
		{"absent is off", nil, false, nil},
		{"include omitted is off", &service.ReferenceMetadataRequest{Fields: &list}, false, nil},
		{"include false is off", &service.ReferenceMetadataRequest{Include: &no, Fields: &list}, false, nil},
		{"include without fields selects all", &service.ReferenceMetadataRequest{Include: &yes}, true, nil},
		{"empty fields selects none", &service.ReferenceMetadataRequest{Include: &yes, Fields: &empty}, true, []string{}},
		{"fields are an allowlist", &service.ReferenceMetadataRequest{Include: &yes, Fields: &list}, true, []string{"source_date"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			include, fields := tc.req.Resolve()
			if include != tc.wantInclude || !reflect.DeepEqual(fields, tc.wantFields) {
				t.Fatalf("Resolve() = (%v, %#v), want (%v, %#v)", include, fields, tc.wantInclude, tc.wantFields)
			}
		})
	}
}

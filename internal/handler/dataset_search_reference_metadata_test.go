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

package handler

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	"ragflow/internal/entity"
	"ragflow/internal/service"
)

func postRetrieval(t *testing.T, fake *fakeSearchDatasetsService, extra string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h := &DatasetsHandler{searchDatasetsService: fake}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/retrieval", strings.NewReader(`{"question":"latest status","dataset_ids":["ds-1"]`+extra+`}`))
	req.Header.Set("Content-Type", "application/json")
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Set("user", &entity.User{ID: "user-1"})
	h.SearchDatasets(c)
	return rec
}

func TestRetrievalReferenceMetadataReachesService(t *testing.T) {
	cases := []struct {
		name        string
		extra       string
		wantInclude bool
		wantFields  []string
	}{
		{"absent is opt-out", ``, false, nil},
		{"include only selects every key", `,"reference_metadata":{"include":true}`, true, nil},
		{"null fields selects every key", `,"reference_metadata":{"include":true,"fields":null}`, true, nil},
		{"empty fields selects none", `,"reference_metadata":{"include":true,"fields":[]}`, true, []string{}},
		{"fields are an allowlist", `,"reference_metadata":{"include":true,"fields":["source_date","doc_type"]}`, true, []string{"source_date", "doc_type"}},
		{"include false wins over fields", `,"reference_metadata":{"include":false,"fields":["source_date"]}`, false, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeSearchDatasetsService{resp: &service.SearchDatasetsResponse{}}
			rec := postRetrieval(t, fake, tc.extra)
			if body := decodeSearchResponse(t, rec); body["code"] != float64(common.CodeSuccess) {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
			include, fields := fake.req.ReferenceMetadata.Resolve()
			if include != tc.wantInclude || !reflect.DeepEqual(fields, tc.wantFields) {
				t.Fatalf("resolved (%v, %#v), want (%v, %#v)", include, fields, tc.wantInclude, tc.wantFields)
			}
		})
	}
}

func TestRetrievalReferenceMetadataReturnsServiceChunks(t *testing.T) {
	fake := &fakeSearchDatasetsService{resp: &service.SearchDatasetsResponse{
		Chunks: []map[string]interface{}{{
			"id":                "c1",
			"document_metadata": map[string]interface{}{"source_date": "2026-03-01"},
		}},
	}}
	rec := postRetrieval(t, fake, `,"reference_metadata":{"include":true,"fields":["source_date"]}`)

	body := decodeSearchResponse(t, rec)
	data, _ := body["data"].(map[string]interface{})
	chunks, _ := data["chunks"].([]interface{})
	if len(chunks) != 1 {
		t.Fatalf("chunks = %v body=%s", chunks, rec.Body.String())
	}
	meta, _ := chunks[0].(map[string]interface{})["document_metadata"].(map[string]interface{})
	if meta["source_date"] != "2026-03-01" {
		t.Fatalf("document_metadata = %v, want source_date 2026-03-01", meta)
	}
}

func TestRetrievalRejectsMalformedReferenceMetadata(t *testing.T) {
	for _, extra := range []string{
		`,"reference_metadata":"all"`,
		`,"reference_metadata":{"include":"yes"}`,
		`,"reference_metadata":{"include":true,"fields":"source_date"}`,
		`,"reference_metadata":{"include":true,"fields":[1]}`,
	} {
		t.Run(extra, func(t *testing.T) {
			fake := &fakeSearchDatasetsService{resp: &service.SearchDatasetsResponse{}}
			rec := postRetrieval(t, fake, extra)
			if body := decodeSearchResponse(t, rec); body["code"] != float64(common.CodeArgumentError) {
				t.Fatalf("code=%v want %d body=%s", body["code"], common.CodeArgumentError, rec.Body.String())
			}
			if fake.req != nil {
				t.Fatalf("service was called with a malformed reference_metadata: %#v", fake.req)
			}
		})
	}
}

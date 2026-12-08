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

package service

import (
	"context"
	"strings"
	"testing"

	"ragflow/internal/engine/types"
)

// docMetadataEngine serves one fixed metadata record per requested document.
type docMetadataEngine struct {
	fakeChatDocEngine
}

func (e *docMetadataEngine) SearchMetadata(_ context.Context, req *types.SearchMetadataRequest) (*types.SearchMetadataResult, error) {
	ids, _ := req.Filter["id"].([]string)
	records := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		records = append(records, map[string]interface{}{
			"id": id,
			"meta_fields": map[string]interface{}{
				"source_date": "2026-03-01",
				"doc_type":    "email",
				"source":      "mailbox",
			},
		})
	}
	return &types.SearchMetadataResult{MetadataRecords: records}, nil
}

func retrievedChunks() []map[string]interface{} {
	return []map[string]interface{}{{
		"chunk_id":            "c1",
		"doc_id":              "d1",
		"kb_id":               "kb1",
		"docnm_kwd":           "status.eml",
		"content_with_weight": "the launch moved",
	}}
}

// referenceMetadataCases drive the chat prompt, the ask prompt and the returned
// references through the same resolved setting.
var referenceMetadataCases = []struct {
	name         string
	promptConfig map[string]interface{}
	kwargs       map[string]interface{}
	want         map[string]string // metadata expected on the chunk
}{
	{
		name:         "include with no fields returns every key",
		promptConfig: map[string]interface{}{"reference_metadata": map[string]interface{}{"include": true}},
		want:         map[string]string{"source_date": "2026-03-01", "doc_type": "email", "source": "mailbox"},
	},
	{
		name:         "empty fields returns none",
		promptConfig: map[string]interface{}{"reference_metadata": map[string]interface{}{"include": true, "fields": []interface{}{}}},
		want:         nil,
	},
	{
		name:         "include false returns none",
		promptConfig: map[string]interface{}{"reference_metadata": map[string]interface{}{"include": false, "fields": []interface{}{"source_date"}}},
		want:         nil,
	},
	{
		name:         "no setting returns none",
		promptConfig: map[string]interface{}{},
		want:         nil,
	},
	{
		name:         "field list is an allowlist",
		promptConfig: map[string]interface{}{"reference_metadata": map[string]interface{}{"include": true, "fields": []interface{}{"source_date", "missing"}}},
		want:         map[string]string{"source_date": "2026-03-01"},
	},
	{
		name:         "request overrides config fields",
		promptConfig: map[string]interface{}{"reference_metadata": map[string]interface{}{"include": true, "fields": []interface{}{"source_date"}}},
		kwargs:       map[string]interface{}{"reference_metadata": map[string]interface{}{"fields": []interface{}{"doc_type"}}},
		want:         map[string]string{"doc_type": "email"},
	},
	{
		name:         "request switches metadata off",
		promptConfig: map[string]interface{}{"reference_metadata": map[string]interface{}{"include": true}},
		kwargs:       map[string]interface{}{"reference_metadata": map[string]interface{}{"include": false}},
		want:         nil,
	},
	{
		name:         "request switches metadata on",
		promptConfig: map[string]interface{}{"reference_metadata": map[string]interface{}{"include": false}},
		kwargs:       map[string]interface{}{"reference_metadata": map[string]interface{}{"include": true, "fields": []interface{}{"source"}}},
		want:         map[string]string{"source": "mailbox"},
	},
}

func assertPromptMetadata(t *testing.T, label, prompt string, want map[string]string) {
	t.Helper()
	for _, key := range []string{"source_date", "doc_type", "source"} {
		line := "├── " + key + ": "
		value, wanted := want[key]
		if wanted {
			if !strings.Contains(prompt, line+value+"\n") {
				t.Errorf("%s prompt is missing %q:\n%s", label, line+value, prompt)
			}
		} else if strings.Contains(prompt, line) {
			t.Errorf("%s prompt must not carry %q:\n%s", label, key, prompt)
		}
	}
}

func TestReferenceMetadataDrivesChatPromptAndReferences(t *testing.T) {
	s := &ChatPipelineService{MetadataSvc: NewMetadataServiceForTest(nil, &docMetadataEngine{})}
	for _, tc := range referenceMetadataCases {
		t.Run(tc.name, func(t *testing.T) {
			kbinfos := map[string]interface{}{"chunks": retrievedChunks()}
			s.attachReferenceMetadata(t.Context(), kbinfos, "tenant-1", tc.promptConfig, tc.kwargs)

			blocks := s.kbPrompt(kbinfos, 8000)
			if len(blocks) != 1 {
				t.Fatalf("blocks = %d, want 1", len(blocks))
			}
			assertPromptMetadata(t, "chat", blocks[0], tc.want)

			refs := chunksFormat(kbinfos["chunks"].([]map[string]interface{}))
			got, _ := refs[0]["document_metadata"].(map[string]interface{})
			if len(got) != len(tc.want) {
				t.Fatalf("reference document_metadata = %v, want %v", got, tc.want)
			}
			for k, v := range tc.want {
				if got[k] != v {
					t.Errorf("reference document_metadata[%s] = %v, want %s", k, got[k], v)
				}
			}
		})
	}
}

func TestReferenceMetadataDrivesAskPrompt(t *testing.T) {
	s := &ChatPipelineService{MetadataSvc: NewMetadataServiceForTest(nil, &docMetadataEngine{})}
	for _, tc := range referenceMetadataCases {
		t.Run(tc.name, func(t *testing.T) {
			kbinfos := map[string]interface{}{"chunks": retrievedChunks()}
			s.attachReferenceMetadata(t.Context(), kbinfos, "tenant-1", tc.promptConfig, tc.kwargs)

			prompt := KbPrompt(NewSourcedChunks(kbinfos["chunks"].([]map[string]interface{})), 8000)
			assertPromptMetadata(t, "ask", prompt, tc.want)
		})
	}
}

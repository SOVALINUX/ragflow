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

package agentic_rag

import (
	"context"
	"strings"
	"testing"

	"ragflow/internal/agent/runtime"
)

func metadataTestChunks() []runtime.RetrievalChunk {
	return []runtime.RetrievalChunk{
		{ID: "c1", DocumentID: "d1", DatasetID: "kb1", DocumentName: "status.eml", Content: "launch moved"},
		{ID: "c2", DocumentID: "d1", DatasetID: "kb1", DocumentName: "status.eml", Content: "new owner"},
		{ID: "c3", DocumentID: "d2", DatasetID: "kb1", DocumentName: "plan.pptx", Content: "baseline"},
	}
}

func useDocMetadata(t *testing.T) {
	t.Helper()
	SetMetadataService(&fakeMetadataService{docMeta: map[string]map[string]any{
		"d1": {"source_date": "2026-03-01", "doc_type": "email"},
		"d2": {"source_date": "2026-01-10", "doc_type": "ppt"},
	}})
	t.Cleanup(func() { SetMetadataService(nil) })
}

func locateHits() []snippetHit {
	var hits []snippetHit
	for _, c := range metadataTestChunks() {
		hits = append(hits, snippetHit{chunk: c, snippet: c.Content})
	}
	return hits
}

func TestLocateResultsCarryDocumentMetadataOncePerDocument(t *testing.T) {
	useDocMetadata(t)
	ctx := WithDocMetadata(WithEvidenceRegistry(context.Background(), NewEvidenceRegistry()), true, nil)

	out := formatLocateResultsXML(ctx, searchBm25ChunksToolName, "launch", locateHits())

	if got := strings.Count(out, "<document_metadata>"); got != 2 {
		t.Fatalf("document_metadata elements = %d, want one per document (2):\n%s", got, out)
	}
	for _, want := range []string{
		`{"doc_type":"email","source_date":"2026-03-01"}`,
		`{"doc_type":"ppt","source_date":"2026-01-10"}`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in:\n%s", want, out)
		}
	}
}

func TestDeepReadCarriesDocumentMetadata(t *testing.T) {
	useDocMetadata(t)
	ctx := WithDocMetadata(WithEvidenceRegistry(context.Background(), NewEvidenceRegistry()), true, []string{"source_date"})

	out := renderChunksXML(ctx, "d1", metadataTestChunks()[:2], "", "")

	if got := strings.Count(out, "<document_metadata>"); got != 1 {
		t.Fatalf("document_metadata elements = %d, want 1 per page:\n%s", got, out)
	}
	if !strings.Contains(out, `<document_metadata>{"source_date":"2026-03-01"}</document_metadata>`) {
		t.Errorf("allowlist not applied:\n%s", out)
	}
	if strings.Contains(out, "doc_type") {
		t.Errorf("doc_type is outside the allowlist:\n%s", out)
	}
}

func TestDocumentMetadataSelectionOffPrintsNothing(t *testing.T) {
	useDocMetadata(t)
	for name, ctx := range map[string]context.Context{
		"not configured": context.Background(),
		"include false":  WithDocMetadata(context.Background(), false, nil),
		"empty fields":   WithDocMetadata(context.Background(), true, []string{}),
	} {
		t.Run(name, func(t *testing.T) {
			ctx = WithEvidenceRegistry(ctx, NewEvidenceRegistry())
			locate := formatLocateResultsXML(ctx, searchBm25ChunksToolName, "launch", locateHits())
			deep := renderChunksXML(ctx, "d1", metadataTestChunks()[:2], "", "")
			if strings.Contains(locate, "document_metadata") || strings.Contains(deep, "document_metadata") {
				t.Fatalf("metadata printed although none was selected:\n%s\n%s", locate, deep)
			}
		})
	}
}

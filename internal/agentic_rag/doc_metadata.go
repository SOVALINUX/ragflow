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
	"encoding/json"
	"strings"

	"go.uber.org/zap"

	"ragflow/internal/agent/runtime"
	"ragflow/internal/common"
)

type docMetadataCtxKey struct{}

// docMetadataSelection is the document-metadata setting of one run: which
// document-level metadata keys the corpus tools print beside their passages.
type docMetadataSelection struct {
	// fields is the allowlist; nil selects every key.
	fields []string
}

// WithDocMetadata returns a copy of ctx that makes the corpus tools of this run
// print each result document's metadata (for example source_date or doc_type),
// so the agent can compare recency and provenance across documents. include and
// fields follow common.ResolveReferenceMetadata: fields nil selects every key,
// an empty non-nil slice selects none. A setting that selects nothing leaves ctx
// unchanged, so a run that opted out pays no metadata lookup.
func WithDocMetadata(ctx context.Context, include bool, fields []string) context.Context {
	if !include || (fields != nil && len(fields) == 0) {
		return ctx
	}
	return context.WithValue(ctx, docMetadataCtxKey{}, docMetadataSelection{fields: fields})
}

// docMetadataFor loads the selected metadata of the documents the chunks belong
// to, keyed by document id. It returns nil when the run selected no metadata,
// when no metadata service is wired, or when no document has any selected key.
// Chunks without a dataset or document id (web results) are skipped. A failed
// lookup is logged and yields no metadata: the passages themselves are still
// valid evidence.
func docMetadataFor(ctx context.Context, chunks []runtime.RetrievalChunk) map[string]map[string]any {
	sel, ok := ctx.Value(docMetadataCtxKey{}).(docMetadataSelection)
	if !ok {
		return nil
	}
	svc := getMetadataService()
	if svc == nil {
		return nil
	}
	var kbIDs, docIDs []string
	seenKB, seenDoc := map[string]struct{}{}, map[string]struct{}{}
	for _, c := range chunks {
		if c.DatasetID == "" || c.DocumentID == "" {
			continue
		}
		if _, dup := seenKB[c.DatasetID]; !dup {
			seenKB[c.DatasetID] = struct{}{}
			kbIDs = append(kbIDs, c.DatasetID)
		}
		if _, dup := seenDoc[c.DocumentID]; !dup {
			seenDoc[c.DocumentID] = struct{}{}
			docIDs = append(docIDs, c.DocumentID)
		}
	}
	if len(docIDs) == 0 {
		return nil
	}
	byDoc, err := svc.MetadataForDocIDs(ctx, kbIDs, docIDs)
	if err != nil {
		common.WarnCtx(ctx, "agentic_rag: document metadata lookup failed", zap.Error(err))
	}
	var allow map[string]struct{}
	if sel.fields != nil {
		allow = make(map[string]struct{}, len(sel.fields))
		for _, f := range sel.fields {
			allow[f] = struct{}{}
		}
	}
	out := make(map[string]map[string]any, len(byDoc))
	for docID, meta := range byDoc {
		picked := make(map[string]any, len(meta))
		for k, v := range meta {
			if allow != nil {
				if _, ok := allow[k]; !ok {
					continue
				}
			}
			picked[k] = v
		}
		if len(picked) > 0 {
			out[docID] = picked
		}
	}
	return out
}

// docMetadataXML renders one document's metadata as a single JSON object inside
// a <document_metadata> element, or "" when the document has none. JSON keeps
// typed values (ISO dates, lists) unambiguous for the model.
func docMetadataXML(meta map[string]any) string {
	if len(meta) == 0 {
		return ""
	}
	raw, err := json.Marshal(meta)
	if err != nil {
		common.Warn("agentic_rag: marshal document metadata", zap.Error(err))
		return ""
	}
	// Element text only needs &, < and > escaped; keeping the JSON quotes literal
	// leaves the object readable as JSON for the model.
	return "<document_metadata>" + metadataTextEscaper.Replace(string(raw)) + "</document_metadata>\n"
}

var metadataTextEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

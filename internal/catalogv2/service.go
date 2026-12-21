package catalogv2

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	searchpb "github.com/prodzombie/quintaedizione.api/api/proto/search/v1"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
	"github.com/prodzombie/quintaedizione.api/internal/mechanics"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

var Kinds = []string{"ability-scores", "alignments", "backgrounds", "classes", "conditions", "damage-types", "equipment", "equipment-categories", "feats", "features", "languages", "levels", "magic-items", "magic-schools", "monsters", "poisons", "proficiencies", "races", "rules", "skills", "species", "subclasses", "subraces", "subspecies", "traits", "spells", "weapon-mastery-properties", "weapon-properties"}

type Record struct {
	Kind, Slug, Language string
	Edition              string
	SourceRevision       string
	Data                 map[string]any `json:"-"`
	Resource             *pb.CatalogResource
	Document             *searchpb.SearchDocument
}

type Loader func(context.Context) ([]Record, error)
type DetailLoader func(context.Context, *pb.CatalogResource) error

type Service struct {
	pb.UnimplementedCatalogServiceServer
	edition  string
	load     Loader
	detail   DetailLoader
	mu       sync.Mutex
	snapshot *snapshot
}

type snapshot struct {
	revision  string
	records   map[string][]Record
	byID      map[string]Record
	outgoing  map[string][]*pb.CatalogRelation
	incoming  map[string][]*pb.CatalogRelation
	documents map[string][]*searchpb.SearchDocument
}

func New(edition string, load Loader, detail DetailLoader) *Service {
	return &Service{edition: edition, load: load, detail: detail}
}

func key(lang, kind, slug string) string { return lang + "\x00" + kind + "\x00" + slug }

func knownKind(kind string) bool {
	return slices.Contains(Kinds, kind)
}

func validReference(ref *pb.Reference) error {
	if !knownKind(ref.GetKind()) {
		return status.Error(codes.InvalidArgument, "reference.kind: unknown resource kind")
	}
	slug := ref.GetSlug()
	if slug == "" || len(slug) > 200 || strings.ContainsAny(slug, "/\x00") {
		return status.Error(codes.InvalidArgument, "reference.slug: invalid identifier")
	}
	return nil
}

func (s *Service) current(ctx context.Context) (*snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.snapshot != nil {
		return s.snapshot, nil
	}
	rows, err := s.load(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return nil, status.FromContextError(ctx.Err()).Err()
		}
		return nil, status.Error(codes.Unavailable, "catalog snapshot unavailable")
	}
	sort.Slice(rows, func(i, j int) bool {
		return key(rows[i].Language, rows[i].Kind, rows[i].Slug) < key(rows[j].Language, rows[j].Kind, rows[j].Slug)
	})
	for i := range rows {
		r := &rows[i]
		r.Edition = s.edition
		r.Resource, err = s.resource(cataloglanguage.WithLanguage(ctx, r.Language), *r)
		if err != nil {
			return nil, err
		}
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		return nil, status.Error(codes.Internal, "cannot encode catalog revision")
	}
	digest := sha256.Sum256(append([]byte(s.edition+"\x00"), encoded...))
	p := &snapshot{revision: fmt.Sprintf("%x", digest), records: map[string][]Record{}, byID: map[string]Record{}, outgoing: map[string][]*pb.CatalogRelation{}, incoming: map[string][]*pb.CatalogRelation{}, documents: map[string][]*searchpb.SearchDocument{}}
	for _, r := range rows {
		p.records[r.Language] = append(p.records[r.Language], r)
		p.byID[key(r.Language, r.Kind, r.Slug)] = r
	}
	for _, r := range rows {
		for _, relation := range relationsFor(p, r) {
			source := key(r.Language, relation.Source.Kind, relation.Source.Slug)
			target := key(r.Language, relation.Target.Kind, relation.Target.Slug)
			p.outgoing[source] = append(p.outgoing[source], relation)
			p.incoming[target] = append(p.incoming[target], relation)
		}
		doc := r.Document
		if doc == nil {
			doc = &searchpb.SearchDocument{ResourceType: r.Kind, Slug: r.Slug, Name: recordName(r)}
		}
		doc = proto.Clone(doc).(*searchpb.SearchDocument)
		if alias, ok := p.byID[key("en", r.Kind, r.Slug)]; ok {
			doc.EnglishName = recordName(alias)
		}
		doc.Name = recordName(r)
		p.documents[r.Language] = append(p.documents[r.Language], doc)
	}
	for lang, docs := range p.documents {
		sort.Slice(docs, func(i, j int) bool {
			if docs[i].Name != docs[j].Name {
				return docs[i].Name < docs[j].Name
			}
			return key(lang, docs[i].ResourceType, docs[i].Slug) < key(lang, docs[j].ResourceType, docs[j].Slug)
		})
		classes := map[string]*searchpb.SearchDocument{}
		for _, doc := range docs {
			if doc.ResourceType == "classes" {
				classes[doc.Slug] = doc
			}
		}
		for _, doc := range docs {
			if doc.ResourceType != "features" {
				continue
			}
			r := p.byID[key(lang, doc.ResourceType, doc.Slug)]
			if object(r.Data["subclass"]) != nil {
				continue
			}
			if class := classes[doc.ClassSlug]; class != nil {
				for _, section := range doc.Sections {
					class.Sections = append(class.Sections, &searchpb.SearchSection{SectionId: "features/" + doc.Slug, Heading: doc.Name, Text: section.Text})
				}
			}
		}
	}
	s.snapshot = p
	return p, nil
}

func (p *snapshot) canonicalRecord(r Record) Record {
	if english, ok := p.byID[key("en", r.Kind, r.Slug)]; ok {
		return english
	}
	return r
}

func recordName(r Record) string {
	if name := str(r.Data["name"]); name != "" {
		return name
	}
	if r.Kind == "levels" {
		for _, field := range []string{"subclass", "class"} {
			if owner := str(object(r.Data[field])["name"]); owner != "" {
				return fmt.Sprint(owner, " ", r.Data["level"])
			}
		}
	}
	return r.Slug
}
func str(v any) string            { s, _ := v.(string); return s }
func object(v any) map[string]any { m, _ := v.(map[string]any); return m }
func array(v any) []any           { a, _ := v.([]any); return a }
func refSlug(v any) string {
	if s := str(v); s != "" {
		return s
	}
	return str(object(v)["slug"])
}
func reference(r Record) *pb.Reference { return &pb.Reference{Kind: r.Kind, Slug: r.Slug} }

func (s *Service) resource(ctx context.Context, r Record) (*pb.CatalogResource, error) {
	data, err := structpb.NewStruct(r.Data)
	if err != nil {
		return nil, status.Error(codes.Internal, "invalid source data")
	}
	result := &pb.CatalogResource{Reference: reference(r), Name: recordName(r), Data: data, Mechanics: mechanics.Project(s.edition, r.Kind, r.Data), ContentLanguage: r.Language, SourceRevision: r.SourceRevision, Blocks: editorialBlocks(r)}
	projectDefinition(result, r)
	if s.detail != nil {
		if err := s.detail(ctx, result); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (s *Service) Get(ctx context.Context, req *pb.GetRequest) (*pb.GetResponse, error) {
	ref := req.GetReference()
	if err := validReference(ref); err != nil {
		return nil, err
	}
	p, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	row, ok := p.byID[key(cataloglanguage.FromContext(ctx), ref.Kind, ref.Slug)]
	if !ok {
		return nil, status.Error(codes.NotFound, "resource not found")
	}
	return &pb.GetResponse{Resource: row.Resource, Revision: p.revision}, nil
}

func (s *Service) BatchGet(ctx context.Context, req *pb.BatchGetRequest) (*pb.BatchGetResponse, error) {
	if len(req.GetReferences()) > 100 {
		return nil, status.Error(codes.InvalidArgument, "references: maximum 100")
	}
	for _, ref := range req.GetReferences() {
		if err := validReference(ref); err != nil {
			return nil, err
		}
	}
	p, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	lang := cataloglanguage.FromContext(ctx)
	response := &pb.BatchGetResponse{Revision: p.revision}

	for _, ref := range req.GetReferences() {
		id := key(lang, ref.Kind, ref.Slug)
		item := &pb.BatchGetItem{Reference: ref}
		if row, ok := p.byID[id]; ok {
			item.Resource = row.Resource
		} else {
			item.Missing = true
		}
		response.Items = append(response.Items, item)
	}
	return response, nil
}

type cursor struct {
	Revision, Scope string
	Offset          int
}

func page(p *snapshot, scope string, request proto.Message, size int32, token string, length int) (start, end int, next string, err error) {
	data, _ := proto.MarshalOptions{Deterministic: true}.Marshal(request)
	hash := sha256.Sum256(data)
	scope = fmt.Sprintf("%s:%x", scope, hash)
	if size < 0 || size > 100 {
		err = status.Error(codes.InvalidArgument, "page_size: expected 0–100")
		return
	}
	if size == 0 {
		size = 20
	}
	if token != "" {
		decoded, e := base64.RawURLEncoding.DecodeString(token)
		var c cursor
		if e != nil || json.Unmarshal(decoded, &c) != nil || c.Offset < 0 || c.Scope != scope {
			err = status.Error(codes.InvalidArgument, "page_token: invalid cursor or scope")
			return
		}
		if c.Revision != p.revision {
			err = status.Error(codes.FailedPrecondition, "page_token: catalog revision expired")
			return
		}
		if c.Offset > length {
			err = status.Error(codes.InvalidArgument, "page_token: offset out of range")
			return
		}
		start = c.Offset
	}
	end = min(start+int(size), length)
	if end < length {
		encoded, _ := json.Marshal(cursor{p.revision, scope, end})
		next = base64.RawURLEncoding.EncodeToString(encoded)
	}
	return
}

func (s *Service) GetCatalogInfo(ctx context.Context, _ *pb.GetCatalogInfoRequest) (*pb.GetCatalogInfoResponse, error) {
	p, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	counts := map[string]int32{}
	for _, row := range p.records[cataloglanguage.FromContext(ctx)] {
		counts[row.Kind]++
	}
	response := &pb.GetCatalogInfoResponse{Edition: s.edition, Languages: []string{"en", "it"}, Revision: p.revision, ContractVersion: "v2"}
	for _, kind := range Kinds {
		if counts[kind] > 0 {
			response.Resources = append(response.Resources, &pb.KindInfo{Kind: kind, Count: counts[kind]})
		}
	}
	return response, nil
}

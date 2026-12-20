package catalogv2

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/go-chi/chi/v5"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func writeError(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	switch status.Code(err) {
	case codes.InvalidArgument:
		code = http.StatusBadRequest
	case codes.NotFound:
		code = http.StatusNotFound
	case codes.FailedPrecondition:
		code = http.StatusConflict
	case codes.Unavailable:
		code = http.StatusServiceUnavailable
	case codes.DeadlineExceeded:
		code = http.StatusGatewayTimeout
	case codes.Canceled:
		code = http.StatusRequestTimeout
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": status.Code(err).String(), "message": status.Convert(err).Message()})
}
func respond(w http.ResponseWriter, result proto.Message, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	data, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(result)
	if err != nil {
		writeError(w, status.Error(codes.Internal, "response encoding failed"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}
func bad(field string) error { return status.Errorf(codes.InvalidArgument, "%s: invalid value", field) }
func parseSize(q url.Values) (int32, error) {
	v := q.Get("page_size")
	if v == "" {
		v = q.Get("$limit")
	}
	if v == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil {
		return 0, bad("page_size")
	}
	return int32(n), nil
}
func token(q url.Values) string {
	if t := q.Get("page_token"); t != "" {
		return t
	}
	return q.Get("$after")
}
func pathRef(r *http.Request) *pb.Reference {
	return &pb.Reference{Kind: chi.URLParam(r, "kind"), Slug: chi.URLParam(r, "slug")}
}
func filtersFromQuery(q url.Values) (*pb.Filters, error) {
	f := &pb.Filters{}
	m := f.ProtoReflect()
	for key, vals := range q {
		if key == "page_size" || key == "page_token" || key == "$limit" || key == "$after" || key == "sort" {
			continue
		}
		d := m.Descriptor().Fields().ByName(protoreflect.Name(key))
		if d == nil {
			return nil, bad(key)
		}
		if !d.IsList() && len(vals) != 1 {
			return nil, bad(key)
		}
		for _, v := range vals {
			var value protoreflect.Value
			var err error
			switch d.Kind() {
			case protoreflect.StringKind:
				value = protoreflect.ValueOfString(v)
			case protoreflect.BoolKind:
				var b bool
				b, err = strconv.ParseBool(v)
				value = protoreflect.ValueOfBool(b)
			case protoreflect.DoubleKind:
				var n float64
				n, err = strconv.ParseFloat(v, 64)
				value = protoreflect.ValueOfFloat64(n)
			case protoreflect.Int32Kind:
				var n int64
				n, err = strconv.ParseInt(v, 10, 32)
				value = protoreflect.ValueOfInt32(int32(n))
			default:
				return nil, bad(key)
			}
			if err != nil {
				return nil, bad(key)
			}
			if d.IsList() {
				m.Mutable(d).List().Append(value)
			} else {
				m.Set(d, value)
			}
		}
	}
	return f, nil
}

func post[Req proto.Message, Res proto.Message](makeRequest func() Req, call func(context.Context, Req) (Res, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			writeError(w, bad("body"))
			return
		}
		req := makeRequest()
		if err = protojson.Unmarshal(data, req); err != nil {
			writeError(w, bad("body"))
			return
		}
		response, err := call(r.Context(), req)
		respond(w, response, err)
	}
}

func (s *Service) MountHTTP(r chi.Router) {
	r.Get("/catalog/{kind}/{slug}", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Get(r.Context(), &pb.GetRequest{Reference: pathRef(r)})
		respond(w, out, err)
	})
	r.Get("/catalog/{kind}", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		size, err := parseSize(q)
		if err != nil {
			writeError(w, err)
			return
		}
		f, err := filtersFromQuery(q)
		if err != nil {
			writeError(w, err)
			return
		}
		out, err := s.List(r.Context(), &pb.ListRequest{Kind: chi.URLParam(r, "kind"), Filters: f, PageSize: size, PageToken: token(q), Sort: q.Get("sort")})
		respond(w, out, err)
	})
	r.Post("/catalog:batchGet", post(func() *pb.BatchGetRequest { return &pb.BatchGetRequest{} }, s.BatchGet))
	r.Get("/catalog/{kind}/{slug}/related", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		size, err := parseSize(q)
		if err != nil {
			writeError(w, err)
			return
		}
		out, err := s.ListRelated(r.Context(), &pb.ListRelatedRequest{Reference: pathRef(r), Direction: q.Get("direction"), Relations: q["relation"], PageSize: size, PageToken: token(q)})
		respond(w, out, err)
	})
	r.Get("/catalog/{kind}/{slug}/progression", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		from, to := q.Get("from_level"), q.Get("to_level")
		if from == "" {
			from = "0"
		}
		if to == "" {
			to = "0"
		}
		a, e := strconv.ParseInt(from, 10, 32)
		b, f := strconv.ParseInt(to, 10, 32)
		if e != nil || f != nil {
			writeError(w, bad("level"))
			return
		}
		out, err := s.GetProgression(r.Context(), &pb.GetProgressionRequest{Reference: pathRef(r), FromLevel: int32(a), ToLevel: int32(b)})
		respond(w, out, err)
	})
	r.Get("/catalog:info", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.GetCatalogInfo(r.Context(), &pb.GetCatalogInfoRequest{})
		respond(w, out, err)
	})
	r.Get("/catalog:search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		query := q.Get("q")
		if query == "" {
			query = q.Get("query")
		}
		out, err := s.Search(r.Context(), &pb.SearchRequest{Query: query, Kinds: q["kind"]})
		respond(w, out, err)
	})
	r.Get("/catalog:searchDocuments", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		size, err := parseSize(q)
		if err != nil {
			writeError(w, err)
			return
		}
		out, err := s.ListSearchDocuments(r.Context(), &pb.ListSearchDocumentsRequest{PageSize: size, PageToken: token(q)})
		respond(w, out, err)
	})
	r.Post("/catalog:list", post(func() *pb.ListRequest { return &pb.ListRequest{} }, s.List))
	r.Post("/catalog:related", post(func() *pb.ListRelatedRequest { return &pb.ListRelatedRequest{} }, s.ListRelated))
	r.Post("/catalog:progression", post(func() *pb.GetProgressionRequest { return &pb.GetProgressionRequest{} }, s.GetProgression))
}

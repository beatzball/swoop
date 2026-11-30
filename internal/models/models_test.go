package models

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/beatzball/swoop/internal/settings"
)

func TestParseOllamaList(t *testing.T) {
	out := "NAME                    ID              SIZE      MODIFIED\n" +
		"qwen3:8b                500a1f067a9f    5.2 GB    2 hours ago\n" +
		"nomic-embed-text:latest 0a109f422b47    274 MB    3 days ago\n" +
		"llama3.2:latest         a80c4f17acd5    2.0 GB    2 weeks ago\n"
	got := parseOllamaList(out)
	want := []string{"qwen3:8b", "llama3.2:latest"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q: in order, embeddings left out", got, want)
	}
	if got := parseOllamaList("NAME ID SIZE MODIFIED\n"); len(got) != 0 {
		t.Fatalf("no models: %q", got)
	}
}

func TestParseModels(t *testing.T) {
	body := []byte(`{"data":[` +
		`{"id":"qwen3-8b","object":"model","owned_by":"kestrel"},` +
		`{"id":"nomic-embed-text","object":"model","owned_by":"kestrel"},` +
		`{"id":"gemma-3","object":"model"}]}`)
	got := parseModels(body)
	want := []served{{id: "qwen3-8b", owner: "kestrel"}, {id: "gemma-3"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v: in order, embeddings left out", got, want)
	}
	if got := parseModels([]byte("not json")); got != nil {
		t.Fatalf("a broken answer lists nothing: %+v", got)
	}
}

func TestServerName(t *testing.T) {
	for _, c := range []struct {
		owners []string
		want   string
	}{
		{[]string{"kestrel", "kestrel"}, "kestrel"},
		{[]string{"llama.cpp"}, "llama.cpp"},
		{[]string{"", "vllm"}, "vllm"},
		// What servers put there when it names nobody.
		{[]string{"organization_owner"}, "local"},
		{[]string{"library"}, "local"},
		{[]string{"System"}, "local"},
		// Printed into the terminal: nothing that is not a plain word.
		{[]string{"two words"}, "local"},
		{[]string{"bad\x1b[31m"}, "local"},
		{[]string{strings.Repeat("x", 33)}, "local"},
		{nil, "local"},
	} {
		var ms []served
		for i, o := range c.owners {
			ms = append(ms, served{id: fmt.Sprint("m", i), owner: o})
		}
		if got := serverName(ms); got != c.want {
			t.Errorf("owners %q: got %q, want %q", c.owners, got, c.want)
		}
	}
}

// The local server is asked over the plain socket, HTTP/1.0, and the
// list, the pick and the Model line all call it by the name it gives.
func TestLocalAgainstAFakeServer(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir()) // no ollama, no claude: only what this test serves
	if name, ids := Local(); name != "" || ids != nil {
		t.Fatalf("no setting, no server: %q %q", name, ids)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"data":[{"id":"qwen3-8b","owned_by":"kestrel"},{"id":"gemma-3","owned_by":"kestrel"}]}`)
	}))
	defer srv.Close()
	if err := settings.Set(settings.LocalURL, srv.URL+"/v1"); err != nil {
		t.Fatal(err)
	}
	name, ids := Local()
	if name != "kestrel" || !reflect.DeepEqual(ids, []string{"qwen3-8b", "gemma-3"}) {
		t.Fatalf("got %q %q", name, ids)
	}
	var found bool
	for _, c := range Choices("") {
		if c.Value == "local:gemma-3" {
			found = c.Title == "kestrel gemma-3"
		}
	}
	if !found {
		t.Fatalf("ctrl-k lists local:gemma-3 as kestrel gemma-3: %+v", Choices(""))
	}
	if err := settings.Set(settings.AI, "local:gemma-3"); err != nil {
		t.Fatal(err)
	}
	if got := Current(); got != "kestrel gemma-3" {
		t.Fatalf("the Model line: %q", got)
	}
	if err := settings.Set(settings.AI, "local:gone"); err != nil {
		t.Fatal(err)
	}
	if got := Current(); got != "local:gone" {
		t.Fatalf("a model the server no longer offers shows as it is: %q", got)
	}
}

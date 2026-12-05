// This file is written by hand, not by the generator.
//
// It pins what the client decodes from an HTML page whose media type's x-html names the values it carries: its
// JSON-LD, a member of its Next.js flight payload and the props of a client component, read from the page at once;
// and that the server writes a page the client reads back the same.

package golden

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/go-api-libs/api/apitest"
)

// flightPage is a page that carries JSON-LD and pushes payload as Next.js does, in two chunks.
func flightPage(t *testing.T, payload string) []byte {
	t.Helper()

	var b strings.Builder

	b.WriteString(`<!DOCTYPE html><html><head><script type="application/ld+json">{"@type":"ProfilePage","mainEntity":{"name":"Ann"}}</script></head><body>`)

	for _, chunk := range []string{payload[:len(payload)/2], payload[len(payload)/2:]} {
		quoted, err := json.Marshal(chunk)
		if err != nil {
			t.Fatal(err)
		}

		b.WriteString(`<script>self.__next_f.push([1,` + string(quoted) + `])</script>`)
	}

	b.WriteString(`</body></html>`)

	return []byte(b.String())
}

func TestGetChannel_HTML(t *testing.T) {
	t.Parallel()

	src, err := url.Parse("https://cdn.example.com/a.mp4")
	if err != nil {
		t.Fatal(err)
	}

	linkedData := LinkedData{{ProfilePage: &ProfilePage{Type: "ProfilePage", MainEntity: &MainEntity{Name: "Ann"}}}}
	channel := Channel{Name: "Ann", Subscribers: 3}

	for _, tc := range []struct {
		name, payload string
		want          ChannelPage
	}{
		{
			name: "with a story",
			payload: "1:I[1,[],\"LiveStory\"]\n" +
				"2:{\"publicChannel\":\"$3\",\"children\":[[\"$\",\"$L1\",null,{\"snaps\":[{\"kind\":\"video\",\"src\":\"https://cdn.example.com/a.mp4\",\"dwellMs\":1500}]}]]}\n" +
				"3:{\"name\":\"Ann\",\"subscribers\":3}\n",
			want: ChannelPage{
				LinkedData: linkedData,
				Channel:    channel,
				Story:      LiveStory{Snaps: Snaps{{Kind: SnapKindVideo, Src: *src, DwellMs: new(1500 * time.Millisecond)}}},
			},
		},
		{
			name:    "without one",
			payload: "2:{\"publicChannel\":{\"name\":\"Ann\",\"subscribers\":3}}\n",
			want:    ChannelPage{LinkedData: linkedData, Channel: channel},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			c, err := NewClient(WithBaseURL(apitest.BodyServer(t, http.StatusOK, "text/html; charset=utf-8", flightPage(t, tc.payload))))
			if err != nil {
				t.Fatal(err)
			}

			got, err := c.GetChannel(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(*got, tc.want) {
				t.Errorf("got %+v, want %+v", *got, tc.want)
			}
		})
	}

	t.Run("an unknown member", func(t *testing.T) {
		t.Parallel()

		c, err := NewClient(WithBaseURL(apitest.BodyServer(t, http.StatusOK, "text/html",
			flightPage(t, "2:{\"publicChannel\":{\"name\":\"Ann\",\"subscribers\":3,\"since\":2020}}\n"))))
		if err != nil {
			t.Fatal(err)
		}

		if _, err := c.GetChannel(t.Context()); err == nil || !strings.Contains(err.Error(), "since") {
			t.Fatalf("got %v, want an error about the unknown member since", err)
		}
	})
}

// channelService returns its page; it implements nothing else.
type channelService struct {
	Service

	page ChannelPage
}

func (s *channelService) GetChannel(context.Context) (*ChannelPage, error) { return &s.page, nil }

func TestGetChannel_server(t *testing.T) {
	t.Parallel()

	src, err := url.Parse("https://cdn.example.com/$a.jpg")
	if err != nil {
		t.Fatal(err)
	}

	want := ChannelPage{
		LinkedData: LinkedData{{VideoObject: &VideoObject{Type: "VideoObject", Name: "</script>"}}},
		Channel:    Channel{Name: "$Ann", Subscribers: 3},
		Story:      LiveStory{Snaps: Snaps{{Kind: SnapKindImage, Src: *src, DwellMs: new(10 * time.Second)}}},
	}

	mux := http.NewServeMux()
	RegisterService(&channelService{page: want}, mux, "")

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	base, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	c, err := NewClient(WithBaseURL(base))
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.GetChannel(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(*got, want) {
		t.Errorf("got %+v, want %+v", *got, want)
	}
}

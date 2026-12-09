// This file is written by hand, not by the generator.
//
// It pins that a response whose body could not be written, as when the client has left or the write deadline has
// passed, gets no second status: the one already sent stands, and the failure is only logged.

package golden

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/go-api-libs/api/server"
)

// trials is a [Service] that answers GetTrial with err where it is set.
type trials struct {
	Service

	err error
}

func (s *trials) GetTrial(context.Context, string) (*Trial, error) {
	if s.err != nil {
		return nil, s.err
	}

	return &Trial{}, nil
}

// unwritable is an [http.ResponseWriter] that keeps every status it is sent and fails every write.
type unwritable struct {
	header http.Header
	codes  []int
}

func (w *unwritable) Header() http.Header       { return w.header }
func (w *unwritable) WriteHeader(code int)      { w.codes = append(w.codes, code) }
func (w *unwritable) Write([]byte) (int, error) { return 0, errors.New("i/o timeout") }

func TestRegisterService_FailedWrite(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{name: "success", want: http.StatusOK},
		{name: "graceful error", err: server.NewError(http.StatusNotFound, errors.New("no such trial")), want: http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			RegisterService(&trials{err: tc.err}, mux, "")

			w := &unwritable{header: http.Header{}}
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/trials/t", nil))

			if want := []int{tc.want}; !slices.Equal(w.codes, want) {
				t.Errorf("sent statuses %v, want %v", w.codes, want)
			}
		})
	}
}

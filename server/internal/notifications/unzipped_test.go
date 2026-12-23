package notifications

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func zipped(t *testing.T, write func(io.Writer) error) *bytes.Buffer {
	t.Helper()
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if err := write(writer); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return &packed
}

func postPacked(api humatest.TestAPI, encoding string, body io.Reader) int {
	return api.Post("/devices/"+phone.DeviceID+"/notifications/batch",
		"Content-Type: application/json", "Content-Encoding: "+encoding, body).Code
}

func TestABatchMayBeCompressed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	body := zipped(t, func(writer io.Writer) error {
		return json.NewEncoder(writer).Encode(h.batch(nil, item(1, nil), item(2, nil)))
	})
	coretest.WantStatus(t, postPacked(api, "gzip", body), http.StatusOK)
	h.wantTotals(t, 2, 1, 2)
}

func TestABodyThatExpandsTooFarIsRefused(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	bomb := zipped(t, func(writer io.Writer) error {
		for range 64 {
			if _, err := writer.Write(bytes.Repeat([]byte(" "), 1<<20)); err != nil {
				return err
			}
		}
		return nil
	})
	coretest.WantStatus(t, postPacked(api, "gzip", bomb), http.StatusRequestEntityTooLarge)
	coretest.WantStatus(t, postPacked(api, "gzip", bytes.NewBufferString("{}")), http.StatusBadRequest)
	coretest.WantStatus(t, postPacked(api, "br", bytes.NewBufferString("{}")), http.StatusUnsupportedMediaType)
	h.wantTotals(t, 0, 0, 0)
}

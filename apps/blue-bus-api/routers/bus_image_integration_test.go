//go:build integration

package routers_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// pngBytes starts with the PNG signature, which is all the sniff reads.
var pngBytes = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)

func busImagesBase(busID string) string { return busesBase + "/" + busID + "/images" }

// uploadImage presigns, seeds the fake at the staging key and attaches.
func (h *holdHarness) uploadImage(admin, busID string, body []byte, replace *string) holdReply {
	h.t.Helper()
	r := h.do(http.MethodPost, busImagesBase(busID)+"/uploads", admin, map[string]any{
		"contentType": "image/png", "size": len(body), "replaceImageId": replace,
	})
	if r.Status != http.StatusOK || r.Body.Data.Kind != "bus.imageUpload" {
		h.t.Fatalf("presign = %d %s", r.Status, r.Raw)
	}
	uploadID, _ := r.Body.Data.Item["uploadId"].(string)
	h.store.Seed("staging/"+busID+"/"+uploadID, body, "image/png")
	return h.do(http.MethodPost, busImagesBase(busID), admin, map[string]any{"uploadId": uploadID, "replaceImageId": replace})
}

func TestBusImageRoutes_AdminOnly(t *testing.T) {
	h := newHoldHarness(t)
	staff := h.token("staff@example.com", enums.RoleStaff)
	customer := h.token("c@example.com", enums.RoleCustomer)
	bus := h.cat.Buses[0].PublicID
	routes := []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, busImagesBase(bus) + "/uploads", map[string]any{"contentType": "image/png", "size": 10}},
		{http.MethodPost, busImagesBase(bus), map[string]any{"uploadId": id.New()}},
		{http.MethodDelete, busImagesBase(bus) + "/" + id.New(), nil},
	}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", rt.body); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s anonymous = %d, want 401", rt.method, rt.path, r.Status)
		}
		for name, tok := range map[string]string{"staff": staff, "customer": customer} {
			if r := h.do(rt.method, rt.path, tok, rt.body); r.Status != http.StatusForbidden {
				t.Errorf("%s %s as %s = %d, want 403", rt.method, rt.path, name, r.Status)
			}
		}
	}
}

func TestBusImageRoutes_Flow(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bus := h.cat.Buses[0].PublicID

	r := h.do(http.MethodPost, busImagesBase(bus)+"/uploads", admin, map[string]any{"contentType": "image/png", "size": len(pngBytes)})
	it := r.Body.Data.Item
	hdrs, _ := it["headers"].(map[string]any)
	if r.Status != http.StatusOK || it["method"] != "PUT" || it["url"] == "" || hdrs == nil || it["expiresAt"] == "" || len(it["uploadId"].(string)) != 26 {
		t.Fatalf("presign = %d %s", r.Status, r.Raw)
	}

	r = h.uploadImage(admin, bus, pngBytes, nil)
	imgs, _ := r.Body.Data.Item["images"].([]any)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "admin.bus" || len(imgs) != 1 {
		t.Fatalf("attach = %d %s", r.Status, r.Raw)
	}
	first, _ := imgs[0].(map[string]any)
	imageID, _ := first["id"].(string)
	if url, _ := first["url"].(string); !strings.HasPrefix(url, "http://img.test/bus-images/"+bus+"/") || first["position"] != float64(1) || len(imageID) != 26 {
		t.Errorf("images[0] = %v", first)
	}

	r = h.do(http.MethodGet, busesBase+"/"+bus, admin, nil)
	if got, _ := r.Body.Data.Item["images"].([]any); r.Status != http.StatusOK || len(got) != 1 {
		t.Errorf("get = %d %s", r.Status, r.Raw)
	}

	r = h.do(http.MethodDelete, busImagesBase(bus)+"/"+imageID, admin, nil)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "admin.bus" || !strings.Contains(r.Raw, `"images":[]`) {
		t.Errorf("delete = %d %s, want 200 with images []", r.Status, r.Raw)
	}
}

func TestBusImageRoutes_ErrorShapes(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bus := h.cat.Buses[0].PublicID

	want := func(name string, r holdReply, status int, code, field, fcode string) {
		t.Helper()
		if r.Status != status || r.Body.Error.Code != code {
			t.Errorf("%s = %d %s, want %d %s", name, r.Status, r.Raw, status, code)
			return
		}
		if field != "" && (len(r.Body.Error.Fields) == 0 || r.Body.Error.Fields[0].Field != field || r.Body.Error.Fields[0].Code != fcode) {
			t.Errorf("%s fields = %+v, want %s %s", name, r.Body.Error.Fields, field, fcode)
		}
	}

	want("bad type", h.do(http.MethodPost, busImagesBase(bus)+"/uploads", admin, map[string]any{"contentType": "image/gif", "size": 10}),
		http.StatusBadRequest, "VALIDATION_FAILED", "contentType", "UNSUPPORTED_TYPE")
	want("too large", h.do(http.MethodPost, busImagesBase(bus)+"/uploads", admin, map[string]any{"contentType": "image/png", "size": 6 << 20}),
		http.StatusBadRequest, "VALIDATION_FAILED", "size", "TOO_LARGE")
	want("unknown image", h.do(http.MethodDelete, busImagesBase(bus)+"/"+id.New(), admin, nil),
		http.StatusNotFound, "BUS_IMAGE_NOT_FOUND", "", "")
	want("unknown upload", h.do(http.MethodPost, busImagesBase(bus), admin, map[string]any{"uploadId": id.New()}),
		http.StatusConflict, "BUS_IMAGE_UPLOAD_NOT_FOUND", "", "")

	// A non-image declared as PNG.
	r := h.uploadImage(admin, bus, []byte("<html><script>alert(1)</script></html>"), nil)
	want("content mismatch", r, http.StatusUnprocessableEntity, "BUS_IMAGE_INVALID", "file", "CONTENT_MISMATCH")

	// Storage down at attach.
	r = h.do(http.MethodPost, busImagesBase(bus)+"/uploads", admin, map[string]any{"contentType": "image/png", "size": len(pngBytes)})
	uploadID, _ := r.Body.Data.Item["uploadId"].(string)
	h.store.Seed("staging/"+bus+"/"+uploadID, pngBytes, "image/png")
	h.store.FailAll = true
	want("storage down", h.do(http.MethodPost, busImagesBase(bus), admin, map[string]any{"uploadId": uploadID}),
		http.StatusServiceUnavailable, "STORAGE_UNAVAILABLE", "", "")
	h.store.FailAll = false

	// Limit: three images, then an add is refused at presign and a replace is not.
	var firstID string
	for i := range 3 {
		r = h.uploadImage(admin, bus, pngBytes, nil)
		if r.Status != http.StatusOK {
			t.Fatalf("attach %d = %d %s", i, r.Status, r.Raw)
		}
		if i == 0 {
			firstID = r.Body.Data.Item["images"].([]any)[0].(map[string]any)["id"].(string)
		}
	}
	want("limit", h.do(http.MethodPost, busImagesBase(bus)+"/uploads", admin, map[string]any{"contentType": "image/png", "size": 10}),
		http.StatusConflict, "BUS_IMAGE_LIMIT", "images", "LIMIT_REACHED")
	if r = h.do(http.MethodPost, busImagesBase(bus)+"/uploads", admin, map[string]any{"contentType": "image/png", "size": 10, "replaceImageId": firstID}); r.Status != http.StatusOK {
		t.Errorf("replace at limit = %d %s", r.Status, r.Raw)
	}
}

func seatMapImages(t *testing.T, r seatReply) []any {
	t.Helper()
	if r.Status != http.StatusOK {
		t.Fatalf("seat map = %d", r.Status)
	}
	imgs, ok := r.Body.Data.Item["busImages"].([]any)
	if !ok {
		t.Fatalf("busImages = %v, want an array", r.Body.Data.Item["busImages"])
	}
	return imgs
}

func TestSeatMap_BusImages(t *testing.T) {
	h := newHoldHarness(t)
	bus := h.cat.Buses[0]
	trip := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok), func(tr *models.Trip) { tr.BusID = bus.ID })
	path := "/api/v1/trips/" + trip.PublicID + "/seats"

	if got := seatMapImages(t, h.get(path)); len(got) != 0 {
		t.Errorf("busImages = %v, want []", got)
	}

	h.setShowImages(t, bus.ID, true)
	imgs := repository.NewBusImageRepository(h.db)
	for i, key := range []string{"bus-images/x/a.png", "bus-images/x/b.png"} {
		if err := imgs.Insert(t.Context(), &models.BusImage{
			PublicID: id.New(), BusID: bus.ID, Position: int16(i + 1), ObjectKey: key, ContentType: "image/png", SizeBytes: 10,
		}); err != nil {
			t.Fatal(err)
		}
	}
	got := seatMapImages(t, h.get(path))
	if len(got) != 2 {
		t.Fatalf("busImages = %v", got)
	}
	for i, want := range []string{"http://img.test/bus-images/x/a.png", "http://img.test/bus-images/x/b.png"} {
		im, _ := got[i].(map[string]any)
		if im["url"] != want || len(im["id"].(string)) != 26 {
			t.Errorf("busImages[%d] = %v, want url %s", i, im, want)
		}
	}
}

func TestSeatMap_ImagesWithStoreDown(t *testing.T) {
	h := newHoldHarness(t)
	bus := h.cat.Buses[0]
	trip := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok), func(tr *models.Trip) { tr.BusID = bus.ID })
	h.setShowImages(t, bus.ID, true)
	if err := repository.NewBusImageRepository(h.db).Insert(t.Context(), &models.BusImage{
		PublicID: id.New(), BusID: bus.ID, Position: 1, ObjectKey: "bus-images/x/a.png", ContentType: "image/png", SizeBytes: 10,
	}); err != nil {
		t.Fatal(err)
	}
	tok := h.token("c@example.com", enums.RoleCustomer)

	h.store.FailAll = true
	before := h.store.CallCount()
	if got := seatMapImages(t, h.get("/api/v1/trips/"+trip.PublicID+"/seats")); len(got) != 1 {
		t.Errorf("busImages = %v, want 1 with the store down", got)
	}
	if r := h.do(http.MethodPost, "/api/v1/holds", tok, holdBody(trip.PublicID, "1A")); r.Status != http.StatusCreated {
		t.Errorf("hold with the store down = %d %s", r.Status, r.Raw)
	}
	if n := h.store.CallCount(); n != before {
		t.Errorf("seat map and hold made %d store calls, want none", n-before)
	}
}

func TestBusImageRoutes_OpenAPISpec(t *testing.T) {
	h := newHoldHarness(t)
	spec, err := h.h.(*engine.Engine).OpenAPI(engine.DocsInfo{Title: "test", Version: "0"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"/api/v1/admin/buses/{busId}/images/uploads":   "post",
		"/api/v1/admin/buses/{busId}/images":           "post",
		"/api/v1/admin/buses/{busId}/images/{imageId}": "delete",
	}
	for path, m := range want {
		if _, ok := spec.Paths.MapOfPathItemValues[path].MapOfOperationValues[m]; !ok {
			t.Errorf("%s %s is not documented", m, path)
		}
	}
}

func (h *holdHarness) setShowImages(t *testing.T, busID uint, on bool) {
	t.Helper()
	if err := h.db.Conn(t.Context()).Exec("UPDATE buses SET show_images = ? WHERE id = ?", on, busID).Error; err != nil {
		t.Fatal(err)
	}
}

func TestBusShowImagesSwitch_Routes(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bus := h.cat.Buses[0]
	trip := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok), func(tr *models.Trip) { tr.BusID = bus.ID })
	if err := repository.NewBusImageRepository(h.db).Insert(t.Context(), &models.BusImage{
		PublicID: id.New(), BusID: bus.ID, Position: 1, ObjectKey: "bus-images/x/a.png", ContentType: "image/png", SizeBytes: 10,
	}); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/trips/" + trip.PublicID + "/seats"

	r := h.do(http.MethodGet, busesBase+"/"+bus.PublicID, admin, nil)
	if r.Status != http.StatusOK || r.Body.Data.Item["showImages"] != false {
		t.Fatalf("default = %d %s, want showImages false", r.Status, r.Raw)
	}
	if got := seatMapImages(t, h.get(path)); len(got) != 0 {
		t.Errorf("switch off: busImages = %v, want []", got)
	}

	r = h.do(http.MethodPatch, busesBase+"/"+bus.PublicID, admin, map[string]any{"showImages": true})
	if r.Status != http.StatusOK || r.Body.Data.Item["showImages"] != true {
		t.Fatalf("patch = %d %s", r.Status, r.Raw)
	}
	if got := seatMapImages(t, h.get(path)); len(got) != 1 {
		t.Errorf("switch on: busImages = %v, want 1", got)
	}
}

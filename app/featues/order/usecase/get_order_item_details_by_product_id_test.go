package usecase

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"pos/app/data/entities"
	"pos/app/domain/request"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// itemDetailsRangeSent calls the handler with query and returns the range it
// passed to the repository.
func itemDetailsRangeSent(t *testing.T, query string) request.GetOrderRange {
	t.Helper()
	gin.SetMode(gin.TestMode)
	productID := primitive.NewObjectID().Hex()
	var got request.GetOrderRange
	repo := &orderAccessRepoStub{
		getItemDetailsByProdFn: func(_ string, _ string, form request.GetOrderRange) ([]entities.OrderItemOrderDetail, error) {
			got = form
			return []entities.OrderItemOrderDetail{}, nil
		},
	}
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/orders/item-details/products/"+productID+query, nil)
	ctx.Params = gin.Params{{Key: "productId", Value: productID}}

	GetOrderItemDetailsByProductId(repo)(ctx)

	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	return got
}

// The POS app asks for a Product's sales history with no range: it gets
// every Line up to now, not none.
func TestGetOrderItemDetailsByProductIdWithNoRangeReadsUpToNow(t *testing.T) {
	before := time.Now()

	got := itemDetailsRangeSent(t, "")

	if !got.StartDate.IsZero() {
		t.Fatalf("start %v, want the zero time", got.StartDate.Time)
	}
	if got.EndDate.Before(before) {
		t.Fatalf("end %v, want now or later", got.EndDate.Time)
	}
}

func TestGetOrderItemDetailsByProductIdKeepsARangeSent(t *testing.T) {
	got := itemDetailsRangeSent(t, "?startDate=2026-12-01T00:00:00Z&endDate=2026-12-02T00:00:00Z")

	if want := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC); !got.StartDate.Equal(want) {
		t.Fatalf("start %v, want %v", got.StartDate.Time, want)
	}
	if want := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC); !got.EndDate.Equal(want) {
		t.Fatalf("end %v, want %v", got.EndDate.Time, want)
	}
}

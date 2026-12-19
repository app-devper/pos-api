package repositories

import (
	"testing"
	"time"

	"pos/app/data/entities"
	"pos/app/domain/constant"
	"pos/app/domain/request"
	"pos/db"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// The shop's day is Thai time: a sale at 03:00 on the 20th (20:00 UTC on
// the 19th) belongs to the 20th, and one at 23:30 on 30 Nov to November.
func TestDashboardChartsCountSalesOnTheShopsDay(t *testing.T) {
	f := newSaleFixture(t)
	analytics := NewOrderAnalyticsEntity(&db.Resource{PosDb: f.pos})
	early := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)    // 03:00 on 20 Dec, Thai time
	lateNov := time.Date(2026, 11, 30, 16, 30, 0, 0, time.UTC) // 23:30 on 30 Nov, Thai time
	f.insert("orders", entities.Order{Id: primitive.NewObjectID(), BranchId: f.branchId, Status: constant.CONFIRMED, Total: 100, CreatedDate: early})
	f.insert("orders", entities.Order{Id: primitive.NewObjectID(), BranchId: f.branchId, Status: constant.CONFIRMED, Total: 50, CreatedDate: lateNov})

	daily, err := analytics.GetOrderDailyChart(request.GetOrderRange{
		StartDate: request.FlexibleTime{Time: early.Add(-24 * time.Hour)}, EndDate: request.FlexibleTime{Time: early.Add(time.Hour)}, BranchId: f.branchId.Hex()})
	if err != nil {
		t.Fatal(err)
	}
	if len(daily) != 1 || daily[0].Date != "2026-12-20" {
		t.Fatalf("want the sale on 2026-12-20, got %+v", daily)
	}

	monthly, err := analytics.GetOrderMonthlyChart(f.branchId.Hex())
	if err != nil {
		t.Fatal(err)
	}
	months := map[string]float64{}
	for _, m := range monthly {
		months[m.Date] = m.TotalRevenue
	}
	if months["2026-11"] != 50 || months["2026-12"] != 100 {
		t.Fatalf("want 50 in 2026-11 and 100 in 2026-12, got %v", months)
	}
}

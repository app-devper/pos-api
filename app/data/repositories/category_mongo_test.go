package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"pos/app/domain/request"
	"pos/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func newCategoryFixture(t *testing.T) (ICategory, *mongo.Database) {
	t.Helper()
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		t.Skip("MONGO_TEST_URI not set")
	}
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	pos := client.Database(fmt.Sprintf("pos_category_test_%d", time.Now().UnixNano()))
	t.Cleanup(func() {
		_ = pos.Drop(ctx)
		_ = client.Disconnect(ctx)
	})
	return NewCategoryEntity(&db.Resource{Client: client, PosDb: pos}), pos
}

// The app's category form sends a description and whether a sale of the
// category needs a customer; both were dropped, so the setting never held.
func TestCategoryKeepsDescriptionAndRequireCustomerOrder(t *testing.T) {
	repo, _ := newCategoryFixture(t)
	created, err := repo.CreateCategory(request.Category{
		Name: "ยาอันตราย", Value: "danger", Description: "ขายเมื่อมีผู้ซื้อ", RequireCustomerOrder: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := repo.GetCategoryById(created.Id.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if got.Description != "ขายเมื่อมีผู้ซื้อ" || !got.RequireCustomerOrder {
		t.Fatalf("stored = %+v, want the description and requireCustomerOrder kept", got)
	}

	updated, err := repo.UpdateCategoryById(created.Id.Hex(), request.Category{
		Name: "ยาอันตราย", Value: "danger", Description: "", RequireCustomerOrder: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Description != "" || updated.RequireCustomerOrder {
		t.Fatalf("updated = %+v, want both cleared by the edit", updated)
	}
}

// A category stored before these fields existed answers them anyway: the app
// reads description as a string.
func TestLegacyCategoryAnswersDescriptionAndRequireCustomerOrder(t *testing.T) {
	repo, pos := newCategoryFixture(t)
	id := primitive.NewObjectID()
	if _, err := pos.Collection("categories").InsertOne(context.Background(),
		bson.M{"_id": id, "name": "เก่า", "value": "OLD", "status": "ACTIVE"}); err != nil {
		t.Fatal(err)
	}

	got, err := repo.GetCategoryById(id.Hex())
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(out, &body); err != nil {
		t.Fatal(err)
	}
	if body["description"] != "" || body["requireCustomerOrder"] != false {
		t.Fatalf("body = %s, want description \"\" and requireCustomerOrder false", out)
	}
}

// A Client with no categories gets the app's built-in ones, so its products'
// codes (Medicine, FoodDrink, …) name real categories; asking again adds none.
func TestCategoriesStartFromTheBuiltInOnes(t *testing.T) {
	repo, _ := newCategoryFixture(t)

	first, err := repo.GetCategoryAll()
	if err != nil {
		t.Fatal(err)
	}
	second, err := repo.GetCategoryAll()
	if err != nil {
		t.Fatal(err)
	}

	if len(first) != len(DefaultCategories) || len(second) != len(DefaultCategories) {
		t.Fatalf("got %d then %d categories, want %d each time", len(first), len(second), len(DefaultCategories))
	}
	byValue := map[string]bool{}
	defaults := 0
	for _, c := range first {
		byValue[c.Value] = true
		if c.Default {
			defaults++
			if c.Value != "NONE" {
				t.Fatalf("default = %s, want NONE (ไม่ระบุประเภท)", c.Value)
			}
		}
	}
	if !byValue["MEDICINE"] || !byValue["FOODDRINK"] || defaults != 1 {
		t.Fatalf("values = %v, %d default(s); want the built-in codes and one default", byValue, defaults)
	}
}

// A Client that has categories of its own, even only deleted ones, is not
// given the built-in ones.
func TestCategoriesOfItsOwnAreNotTopped(t *testing.T) {
	repo, _ := newCategoryFixture(t)
	created, err := repo.CreateCategory(request.Category{Name: "ยาอันตราย", Value: "danger"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.RemoveCategoryById(created.Id.Hex(), "tester"); err != nil {
		t.Fatal(err)
	}

	items, err := repo.GetCategoryAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("got %+v, want none: the Client's only category was deleted", items)
	}
}

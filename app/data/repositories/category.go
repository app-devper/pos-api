package repositories

import (
	"context"
	"pos/app/core/utils"
	"pos/app/data/entities"
	"pos/app/domain/constant"
	"pos/app/domain/request"
	"pos/db"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type categoryEntity struct {
	categoryRepo *mongo.Collection
}

type ICategory interface {
	CreateIndex() (string, error)
	GetCategoryAll() ([]entities.Category, error)
	CreateCategory(form request.Category) (*entities.Category, error)
	GetCategoryById(id string) (*entities.Category, error)
	RemoveCategoryById(id string, updatedBy string) (*entities.Category, error)
	UpdateCategoryById(id string, form request.Category) (*entities.Category, error)
	UpdateDefaultCategoryById(id string) (*entities.Category, error)
}

func NewCategoryEntity(resource *db.Resource) ICategory {
	categoryRepo := resource.PosDb.Collection("categories")
	entity := &categoryEntity{categoryRepo: categoryRepo}
	ensureCollectionIndex(entity, "categories")
	return entity
}

func (entity *categoryEntity) UpdateDefaultCategoryById(id string) (*entities.Category, error) {
	logrus.Info("UpdateDefaultCategoryById")
	ctx, cancel := utils.InitContext()
	defer cancel()

	_, err := entity.categoryRepo.UpdateMany(ctx, bson.M{}, bson.M{"$set": bson.M{
		"default": false,
	}})
	if err != nil {
		return nil, err
	}

	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	isReturnNewDoc := options.After
	opts := &options.FindOneAndUpdateOptions{
		ReturnDocument: &isReturnNewDoc,
	}
	var data entities.Category
	err = entity.categoryRepo.FindOneAndUpdate(ctx, bson.M{"_id": objId}, bson.M{"$set": bson.M{
		"default":     true,
		"updatedDate": time.Now(),
	}}, opts).Decode(&data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// DefaultCategories are the categories the POS app shipped built in, by
// code (stored upper-cased; the app compares codes ignoring case, so a
// product saved with "Medicine" is in MEDICINE). NONE is the default.
var DefaultCategories = []struct{ Name, Value string }{
	{"ไม่ระบุประเภท", "NONE"},
	{"ยารักษาโรค", "MEDICINE"},
	{"ผลิตภัณฑ์เสริมอาหาร", "DIETARYSUPPLEMENT"},
	{"ผลิตภัณฑ์เสริมความงาม", "BEAUTYPRODUCTS"},
	{"อุปกรณ์ทางการแพทย์", "MEDICALEQUIPMENT"},
	{"อุปกรณ์อื่นๆ", "OTHEREQUIPMENT"},
	{"อาหาร/เครื่องดื่ม", "FOODDRINK"},
	{"สินค้าต้นทุน/โฆษณา", "COSTADVERTISING"},
	{"สินค้าอื่นๆ", "GENERAL"},
}

// seedDefaultCategories gives a Client with no categories at all (deleted
// ones count) the built-in ones. Two first requests at once may both try:
// the unique index on value turns the second into duplicate-key errors,
// which are ignored.
func (entity *categoryEntity) seedDefaultCategories(ctx context.Context) error {
	count, err := entity.categoryRepo.CountDocuments(ctx, bson.M{})
	if err != nil || count > 0 {
		return err
	}
	now := time.Now()
	docs := make([]interface{}, 0, len(DefaultCategories))
	for i, c := range DefaultCategories {
		docs = append(docs, entities.Category{
			Id:          primitive.NewObjectID(),
			Name:        c.Name,
			Value:       c.Value,
			Status:      constant.ACTIVE,
			Default:     i == 0,
			CreatedDate: now,
			UpdatedDate: now,
		})
	}
	_, err = entity.categoryRepo.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
	if mongo.IsDuplicateKeyError(err) {
		return nil
	}
	return err
}

func (entity *categoryEntity) GetCategoryAll() ([]entities.Category, error) {
	logrus.Info("GetCategoryAll")
	ctx, cancel := utils.InitContext()
	defer cancel()
	if err := entity.seedDefaultCategories(ctx); err != nil {
		return nil, err
	}
	var items []entities.Category
	cursor, err := entity.categoryRepo.Find(ctx, bson.M{
		"$or": []bson.M{
			{"status": bson.M{"$exists": false}},
			{"status": ""},
			{"status": constant.ACTIVE},
			{"status": constant.INACTIVE},
		},
	})
	if err != nil {
		return nil, err
	}
	items = []entities.Category{}
	if err = cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (entity *categoryEntity) CreateCategory(form request.Category) (*entities.Category, error) {
	logrus.Info("CreateCategory")
	ctx, cancel := utils.InitContext()
	defer cancel()
	data := entities.Category{
		Id:     primitive.NewObjectID(),
		Name:   form.Name,
		Value:  strings.ToUpper(form.Value),
		Status: constant.ACTIVE,

		Description:          form.Description,
		RequireCustomerOrder: form.RequireCustomerOrder,
		CreatedDate:          time.Now(),
		UpdatedDate:          time.Now(),
	}
	_, err := entity.categoryRepo.InsertOne(ctx, data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

func (entity *categoryEntity) GetCategoryById(id string) (*entities.Category, error) {
	logrus.Info("GetCategoryById")
	ctx, cancel := utils.InitContext()
	defer cancel()
	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	var data entities.Category
	err = entity.categoryRepo.FindOne(ctx, bson.M{"_id": objId}).Decode(&data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

func (entity *categoryEntity) RemoveCategoryById(id string, updatedBy string) (*entities.Category, error) {
	logrus.Info("RemoveCategoryById")
	ctx, cancel := utils.InitContext()
	defer cancel()
	var data entities.Category
	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	isReturnNewDoc := options.After
	opts := &options.FindOneAndUpdateOptions{
		ReturnDocument: &isReturnNewDoc,
	}
	err = entity.categoryRepo.FindOneAndUpdate(ctx, bson.M{"_id": objId}, bson.M{"$set": bson.M{
		"status":      constant.ARCHIVED,
		"updatedBy":   updatedBy,
		"updatedDate": time.Now(),
	}}, opts).Decode(&data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

func (entity *categoryEntity) UpdateCategoryById(id string, form request.Category) (*entities.Category, error) {
	logrus.Info("UpdateCategoryById")
	ctx, cancel := utils.InitContext()
	defer cancel()
	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	isReturnNewDoc := options.After
	opts := &options.FindOneAndUpdateOptions{
		ReturnDocument: &isReturnNewDoc,
	}
	var data entities.Category
	err = entity.categoryRepo.FindOneAndUpdate(ctx, bson.M{"_id": objId}, bson.M{"$set": bson.M{
		"name":                 form.Name,
		"value":                strings.ToUpper(form.Value),
		"description":          form.Description,
		"requireCustomerOrder": form.RequireCustomerOrder,
		"updatedDate":          time.Now(),
	}}, opts).Decode(&data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

func (entity *categoryEntity) CreateIndex() (string, error) {
	ctx, cancel := utils.InitContext()
	defer cancel()
	mod := mongo.IndexModel{
		Keys:    bson.D{{Key: "value", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	ind, err := entity.categoryRepo.Indexes().CreateOne(ctx, mod)
	return ind, err
}

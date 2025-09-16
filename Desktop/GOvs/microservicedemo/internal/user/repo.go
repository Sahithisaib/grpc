package user

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Name      string             `bson:"name"`
	Email     string             `bson:"email"`
	CreatedAt time.Time          `bson:"created_at"`
}

var ErrNotFound = errors.New("user not found")

type Repository interface {
	Init(ctx context.Context) error
	Create(ctx context.Context, u *User) (primitive.ObjectID, error)
	Get(ctx context.Context, id primitive.ObjectID) (*User, error)
	List(ctx context.Context, skip, limit int64) ([]*User, int64, error)
	Delete(ctx context.Context, id primitive.ObjectID) (bool, error)
}

type MongoRepo struct {
	coll *mongo.Collection
}

func NewMongoRepo(client *mongo.Client, coll *mongo.Collection) *MongoRepo {
	return &MongoRepo{coll: coll}
}

func (r *MongoRepo) Init(ctx context.Context) error {
	idxs := []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "created_at", Value: -1}}},
	}
	_, err := r.coll.Indexes().CreateMany(ctx, idxs)
	return err
}

func (r *MongoRepo) Create(ctx context.Context, u *User) (primitive.ObjectID, error) {
	u.ID = primitive.NilObjectID
	u.CreatedAt = time.Now().UTC()
	res, err := r.coll.InsertOne(ctx, u)
	if err != nil {
		return primitive.NilObjectID, err
	}
	return res.InsertedID.(primitive.ObjectID), nil
}

func (r *MongoRepo) Get(ctx context.Context, id primitive.ObjectID) (*User, error) {
	var u User
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&u)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (r *MongoRepo) List(ctx context.Context, skip, limit int64) ([]*User, int64, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetSkip(skip).SetLimit(limit)
	cur, err := r.coll.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)

	var users []*User
	for cur.Next(ctx) {
		var u User
		if err := cur.Decode(&u); err != nil {
			return nil, 0, err
		}
		users = append(users, &u)
	}

	total, _ := r.coll.CountDocuments(ctx, bson.M{})
	return users, total, cur.Err()
}

func (r *MongoRepo) Delete(ctx context.Context, id primitive.ObjectID) (bool, error) {
	res, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return false, err
	}
	return res.DeletedCount == 1, nil
}

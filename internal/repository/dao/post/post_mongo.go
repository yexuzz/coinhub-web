package post

import (
	"context"
	"github.com/bwmarrin/snowflake"
	"github.com/yexuzz/coinhub-web/internal/dto/input"
	"github.com/yexuzz/coinhub-web/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type MongoPostDao struct {
	//client   *mongo.Client
	//database *mongo.Database
	col  *mongo.Collection
	node *snowflake.Node
}

func NewMongoPostDao(database *mongo.Database, node *snowflake.Node) PostDao {
	return &MongoPostDao{
		col:  database.Collection("post"),
		node: node,
	}
}

func (m *MongoPostDao) TransactionDemo(ctx context.Context, bizFunc func(txDao PostDao) error) error {
	//TODO implement me
	panic("implement me")
}

func (m *MongoPostDao) InsertPost(ctx context.Context, post model.Post) (model.Post, error) {
	post.ID = m.node.Generate().Int64()
	_, err := m.col.InsertOne(ctx, post)
	return post, err
}

func (m *MongoPostDao) DeletePostByIDAndUserID(ctx context.Context, id int64, userID string) error {
	//TODO implement me
	panic("implement me")
}

func (m *MongoPostDao) UpdatePostByIDAndUserID(ctx context.Context, post model.Post) error {
	filter := bson.M{"id": post.ID, "author_id": post.AuthorID}
	update := bson.D{bson.E{Key: "$set", Value: bson.M{
		"title":       post.Title,
		"content":     post.Content,
		"update_time": time.Now().UnixMilli(),
		"status":      post.Status,
	}}}
	_, err := m.col.UpdateOne(ctx, filter, update)
	return err
}

func (m *MongoPostDao) FindPostByID(ctx context.Context, id int64) (model.Post, error) {
	//TODO implement me
	panic("implement me")
}

func (m *MongoPostDao) FindPostList(ctx context.Context, input input.AuthorPostListReq) ([]model.Post, int64, error) {
	//TODO implement me
	panic("implement me")
}

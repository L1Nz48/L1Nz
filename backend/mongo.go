package main

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var db *mongo.Database

// initMongo connects to MongoDB Atlas, seeds each collection if empty,
// then loads all data into the global vars used by the HTTP handlers.
// Set MONGO_URI env var to override the default connection string.
func initMongo() {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb+srv://L1Nz:1212312121@portfolio.495pcwa.mongodb.net/?appName=portfolio"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatalf("MongoDB connect: %v", err)
	}

	if err = client.Ping(ctx, nil); err != nil {
		log.Fatalf("MongoDB ping: %v", err)
	}

	db = client.Database("portfolio")
	log.Println("Connected to MongoDB Atlas")

	seedAll(ctx)
	loadAll(ctx)
}

// ---------------------------------------------------------------------------
// Seeding — inserts default data from data.go if a collection is empty.
// ---------------------------------------------------------------------------

func seedAll(ctx context.Context) {
	seedOne(ctx, "profile", profile)
	seedOne(ctx, "about", about)
	seedSlice(ctx, "skills", toAny(skillGroups))
	seedSlice(ctx, "projects", toAny(projects))
	seedSlice(ctx, "certificates", toAny(certificates))
	seedOne(ctx, "contact", contact)
}

func seedOne(ctx context.Context, name string, doc any) {
	c := db.Collection(name)
	n, err := c.CountDocuments(ctx, bson.D{})
	if err != nil || n > 0 {
		return
	}
	if _, err = c.InsertOne(ctx, doc); err != nil {
		log.Printf("seed %s: %v", name, err)
	} else {
		log.Printf("Seeded %q collection", name)
	}
}

func seedSlice(ctx context.Context, name string, docs []any) {
	if len(docs) == 0 {
		return
	}
	c := db.Collection(name)
	n, err := c.CountDocuments(ctx, bson.D{})
	if err != nil || n > 0 {
		return
	}
	if _, err = c.InsertMany(ctx, docs); err != nil {
		log.Printf("seed %s: %v", name, err)
	} else {
		log.Printf("Seeded %q collection (%d docs)", name, len(docs))
	}
}

// toAny converts any typed slice to []any so InsertMany is happy.
func toAny[T any](s []T) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// ---------------------------------------------------------------------------
// Loading — reads MongoDB collections into the global vars.
// ---------------------------------------------------------------------------

func loadAll(ctx context.Context) {
	if err := db.Collection("profile").FindOne(ctx, bson.D{}).Decode(&profile); err != nil {
		log.Printf("load profile: %v", err)
	}

	if err := db.Collection("about").FindOne(ctx, bson.D{}).Decode(&about); err != nil {
		log.Printf("load about: %v", err)
	}

	skillGroups = nil
	if cur, err := db.Collection("skills").Find(ctx, bson.D{}); err == nil {
		if err = cur.All(ctx, &skillGroups); err != nil {
			log.Printf("load skills: %v", err)
		}
	}

	projects = nil
	if cur, err := db.Collection("projects").Find(ctx, bson.D{}); err == nil {
		if err = cur.All(ctx, &projects); err != nil {
			log.Printf("load projects: %v", err)
		}
	}

	certificates = nil
	if cur, err := db.Collection("certificates").Find(ctx, bson.D{}); err == nil {
		if err = cur.All(ctx, &certificates); err != nil {
			log.Printf("load certificates: %v", err)
		}
	}

	if err := db.Collection("contact").FindOne(ctx, bson.D{}).Decode(&contact); err != nil {
		log.Printf("load contact: %v", err)
	}

	log.Println("Portfolio data loaded from MongoDB")
}

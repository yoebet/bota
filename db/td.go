package db

import (
	"context"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Code  string `gorm:"type:varchar(255)"`
	Price uint
}

func TestDB() {

	dsn := "root:DCivEOdJ1eorrrSqM@tcp(47.236.11.8:13306)/hyperliquid-trading-bot?charset=utf8mb4&parseTime=True&loc=UTC"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	// Migrate the schema
	err = db.AutoMigrate(&Product{})
	if err != nil {
		panic(err)
	}

	p := Product{Code: "D42", Price: 100}

	// Create
	err = gorm.G[Product](db).Create(ctx, &p)
	if err != nil {
		panic(err)
	}
	fmt.Println(p)

	// Read
	product, err := gorm.G[Product](db).Where("id = ?", p.ID).First(ctx)
	products, err := gorm.G[Product](db).Where("code = ?", "D42").Find(ctx)
	fmt.Println(products)

	// Update - update product's price to 200
	rowsAffected, err := gorm.G[Product](db).Where("id = ?", product.ID).Update(ctx, "Price", 200)
	if err != nil {
		panic(err)
	}
	fmt.Println(rowsAffected)
	// Update - update multiple fields
	rowsAffected, err = gorm.G[Product](db).Where("id = ?", product.ID).Updates(ctx, Product{Price: 200, Code: "F42"})
	fmt.Println(rowsAffected)

	// Delete - delete product
	rowsAffected, err = gorm.G[Product](db).Where("id = ?", product.ID).Delete(ctx)
	fmt.Println(rowsAffected)
}

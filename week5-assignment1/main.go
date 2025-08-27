package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Menu struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
}

var menuItems = []Menu{
	{ID: "1", Name: "ข้าวมันไก่", Category: "อาหารจานหลัก", Price: 45},
	{ID: "2", Name: "ผัดกระเพราหมูตุ๋น", Category: "อาหารจานหลัก", Price: 60},
	{ID: "3", Name: "ไอศกรีมกะทิ", Category: "ของหวาน", Price: 30},
	{ID: "4", Name: "ชาไทยเย็น", Category: "เครื่องดื่ม", Price: 25},
}

// filter ตาม category
func getMenuByCategory(c *gin.Context) {
	category := c.Query("category")
	result := []Menu{}

	for _, item := range menuItems {
		if item.Category == category {
			result = append(result, item)
		}
	}

	c.JSON(http.StatusOK, result)
}

// filter ตามราคา
func getMenuByPrice(c *gin.Context) {
	priceStr := c.Query("price")
	price, _ := strconv.ParseFloat(priceStr, 64)

	result := []Menu{}
	for _, item := range menuItems {
		if item.Price <= price {
			result = append(result, item)
		}
	}

	c.JSON(http.StatusOK, result)
}

func main() {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		api.GET("/menu/category", getMenuByCategory) // ✅ filter แค่ category
		api.GET("/menu/price", getMenuByPrice)       // ✅ filter แค่ราคา
	}

	r.Run(":8080")
}

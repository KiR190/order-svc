package main

import (
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

func generateOrder() Order {
	gofakeit.Seed(time.Now().UnixNano())

	track := "WB" + gofakeit.LetterN(10)
	transaction := gofakeit.UUID()
	customerID := "cust_" + gofakeit.LetterN(6)
	dateCreated := time.Now().UTC().Truncate(time.Second)

	// Генерируем товары
	itemsCount := gofakeit.Number(1, 5)
	items := make([]Item, 0, itemsCount)
	brands := []string{"Bethesda", "Ubisoft", "Nintendo", "Rockstar", "CD Projekt"}
	itemNames := []string{"Collector's Edition", "DLC Pack", "In-Game Skin", "Loot Box", "Season Pass"}
	sizes := []string{"0", "S", "M", "L"}
	statuses := []int{200, 201, 202, 203, 210, 301}

	goodsTotal := 0
	for i := 0; i < itemsCount; i++ {
		price := gofakeit.Number(100, 5000)
		sale := gofakeit.Number(0, 70)
		total := price * (100 - sale) / 100

		it := Item{
			ChrtID:      gofakeit.Number(1_000_000, 9_999_999),
			TrackNumber: track,
			Price:       price,
			Rid:         gofakeit.UUID(),
			Name:        gofakeit.RandomString(itemNames),
			Sale:        sale,
			Size:        gofakeit.RandomString(sizes),
			TotalPrice:  total,
			NmID:        gofakeit.Number(1_000_000, 9_999_999),
			Brand:       gofakeit.RandomString(brands),
			Status:      gofakeit.RandomInt(statuses),
		}
		items = append(items, it)
		goodsTotal += total
	}

	deliveryCost := gofakeit.Number(0, 3000)
	customFee := gofakeit.Number(0, 200)
	amount := goodsTotal + deliveryCost + customFee

	order := Order{
		OrderUID:    transaction,
		TrackNumber: track,
		Entry:       gofakeit.RandomString([]string{"WBIL", "STEAM", "EPIC", "GOG"}),
		Delivery: Delivery{
			Name:    gofakeit.Name(),
			Phone:   "+7" + gofakeit.Phone(),
			Zip:     gofakeit.Zip(),
			City:    gofakeit.City(),
			Address: gofakeit.Street() + " " + gofakeit.StreetNumber(),
			Region:  gofakeit.State(),
			Email:   gofakeit.Email(),
		},
		Payment: Payment{
			Transaction:  transaction,
			RequestID:    "",
			Currency:     gofakeit.CurrencyShort(),
			Provider:     gofakeit.RandomString([]string{"wbpay", "paypal", "stripe", "sbp"}),
			Amount:       amount,
			PaymentDt:    dateCreated.Unix(),
			Bank:         gofakeit.RandomString([]string{"alpha", "sber", "tbank", "vtb"}),
			DeliveryCost: deliveryCost,
			GoodsTotal:   goodsTotal,
			CustomFee:    customFee,
		},
		Items:             items,
		Locale:            "en",
		InternalSignature: "",
		CustomerID:        customerID,
		DeliveryService:   gofakeit.RandomString([]string{"meest", "dhl", "fedex", "ups"}),
		Shardkey:          gofakeit.DigitN(2),
		SmID:              gofakeit.Number(1, 500),
		DateCreated:       dateCreated,
		OofShard:          gofakeit.DigitN(1),
	}

	return order
}

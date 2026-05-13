package main

import (
    "fmt"
    "log"
    "github.com/gocolly/colly/v2"
)

func main() {
    username := "instagram" // тестовый профиль
    url := "https://www.instagram.com/" + username + "/"
    
    fmt.Println("Парсинг профиля:", username)
    
    c := colly.NewCollector()
    
    // Логируем посещение
    c.OnRequest(func(r *colly.Request) {
        fmt.Println("Заходим на:", r.URL.String())
    })
    
    // Парсим название профиля
    c.OnHTML("meta[property='og:title']", func(e *colly.HTMLElement) {
        fmt.Println("Название:", e.Attr("content"))
    })
    
    // Парсим описание
    c.OnHTML("meta[property='og:description']", func(e *colly.HTMLElement) {
        fmt.Println("Описание:", e.Attr("content"))
    })
    
    // Парсим картинку
    c.OnHTML("meta[property='og:image']", func(e *colly.HTMLElement) {
        fmt.Println("Аватарка:", e.Attr("content"))
    })
    
    // Если ничего не нашли
    c.OnScraped(func(r *colly.Response) {
        fmt.Println("Парсинг завершен")
    })
    
    err := c.Visit(url)
    if err != nil {
        log.Fatal("Ошибка:", err)
    }
}
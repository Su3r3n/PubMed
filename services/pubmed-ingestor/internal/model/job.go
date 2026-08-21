package model

// FetchJob описывает одну страницу для скачивания через пагинацию
type FetchJob struct {
	Term     string // Поисковый запрос (например: "cancer")
	RetStart int    // Смещение (с какой статьи начать)
	RetMax   int    // Размер пачки (сколько статей забрать)
}

package calendar

import (
	"fmt"

	"github.com/Jeltok88/app/events"
)

var eventsMap = make(map[string]events.Event) // мапа событий

func AddEvent(key string, e events.Event) { // принимаем события в аргументе
	eventsMap[key] = e                         // добавляем события по ключу
	fmt.Println("Событие добавлено:", e.Title) // выводим лог для проверки
}

func GetEvent(key string) { // получаем событие по ключу
	if event, ok := eventsMap[key]; ok { // проверяем наличие события по ключу
		fmt.Println("Событие найдено:", event.Title) // выводим лог для проверки
	} else {
		fmt.Println("Событие не найдено") // выводим лог для проверки
	}
}

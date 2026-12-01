package entity

import "errors"

var (
	ErrRequestKeyReuse  = errors.New("ключ подтверждения уже использован для другой брони")
	ErrInput            = errors.New("некорректные параметры")
	ErrFull             = errors.New("на эти даты нет мест")
	ErrCapacityConflict = errors.New("вместимость ниже числа гостей в подтверждённой брони")
	ErrPrice            = errors.New("стоимость изменилась")
	ErrAccess           = errors.New("операция недоступна")
	ErrUnauthenticated  = errors.New("требуется вход")
	ErrEmailTaken       = errors.New("почта уже зарегистрирована")
	ErrFields           = errors.New("некорректные даты, категория или значения полей")
)

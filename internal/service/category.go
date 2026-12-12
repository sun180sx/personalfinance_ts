package service

import (
	"errors"
	"personal-finance/internal/model"
	"strings"
)

type CategoryService struct {
	categories []model.Category
	nextID     int64
}

func NewCategoryService() *CategoryService {
	return &CategoryService{
		nextID: 1,
	}
}

func (c *CategoryService) Create(name string, types string) (model.Category, error) {
	name = strings.TrimSpace(name)

	types = strings.ToLower(strings.TrimSpace(types))

	if name == "" {
		return model.Category{}, errors.New("имя категории не может быть пустым")
	}

	if types != "income" && types != "expense" {
		return model.Category{}, errors.New("такого типа категории не может быть")
	}

	category := model.Category{
		ID:   c.nextID,
		Name: name,
		Type: types,
	}
	c.categories = append(c.categories, category)
	c.nextID++

	return category, nil
}

func (c *CategoryService) GetAll() []model.Category {
	duplicate := make([]model.Category, len(c.categories))
	copy(duplicate, c.categories)

	return duplicate
}

func (c *CategoryService) GetByID(id int64) (model.Category, error) {
	for _, result := range c.categories {
		if result.ID == id {
			return result, nil
		}
	}
	return model.Category{}, errors.New("такой категории нет")
}

func (c *CategoryService) Update(id int64, name string, types string) error {
	name = strings.TrimSpace(name)

	types = strings.ToLower(strings.TrimSpace(types))

	if name == "" {
		return errors.New("имя категории не может быть пустым")
	}

	if types != "income" && types != "expense" {
		return errors.New("такого типа категории не может быть")
	}

	for i := range c.categories {
		if c.categories[i].ID == id {
			c.categories[i].Name = name
			c.categories[i].Type = types

			return nil
		}
	}

	return errors.New("такой категории нет")
}

func (c *CategoryService) Delete(id int64) error {
	for i := range c.categories {
		if c.categories[i].ID == id {
			c.categories = append(c.categories[:i], c.categories[i+1:]...)
			return nil
		}
	}
	return errors.New("такой категории нет")
}

package service

import (
	"errors"

	"proyect/internal/model"
	"proyect/internal/store"
)

type Service struct {
	store store.Store
}

func New(s store.Store) *Service {
	return &Service{
		store: s,
	}
}

func (s *Service) ObtenTodosLosLibros() ([]*model.Libro, error) {
	libros, err := s.store.GetAll()
	if err != nil {
		return nil, err
	}

	return libros, nil
}

func (s *Service) ObtenLibroPorID(id int) (*model.Libro, error) {
	return s.store.GetByID(id)
}

func (s *Service) CrearLibro(libro model.Libro) (*model.Libro, error) {
	if libro.Titulo == "" {
		return nil, errors.New("necesitamos el titulo")
	}
	return s.store.Create(&libro)
}

func (s *Service) UpdateAllLibro(id int, libro model.Libro) (*model.Libro, error) {
	if libro.Titulo == "" {
		return nil, errors.New("necesitamos el titulo")
	}
	return s.store.Update(id, &libro)
}

func (s *Service) RemoverLibro(id int) error {
	return s.store.Delete(id)
}

package store

import (
    "be_test/internal/model"
)

// MemoryItemStore adalah penyimpanan in-memory sederhana.
// TODO: Kandidat mengimplementasikan isi struct, concurrency-safe jika perlu.
type MemoryItemStore struct {
    // TODO: tambahkan map untuk menyimpan item dan mutex
}

func NewMemoryItemStore() *MemoryItemStore {
    return &MemoryItemStore{}
}

func (m *MemoryItemStore) Create(name string) (model.Item, error) {
    panic("TODO: implement Create")
}

func (m *MemoryItemStore) Get(id string) (model.Item, error) {
    panic("TODO: implement Get")
}

func (m *MemoryItemStore) List() ([]model.Item, error) {
    panic("TODO: implement List")
}

func (m *MemoryItemStore) Update(id string, name *string, done *bool) (model.Item, error) {
    panic("TODO: implement Update")
}

func (m *MemoryItemStore) Delete(id string) error {
    panic("TODO: implement Delete")
}
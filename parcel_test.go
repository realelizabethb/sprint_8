package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	if err != nil {
		t.Fatalf("error match with data base: %v", err)
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	if err != nil {
		t.Fatalf("error with add parcel: %v", err)
	}
	if id == 0 {
		t.Fatalf("0 cant be id")
	}
	parcel.Number = id
	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	gettingParcel, err := store.Get(id)
	if err != nil {
		t.Fatalf("wrong id: %v", err)
	}
	if gettingParcel.Client != parcel.Client {
		t.Errorf("dont match Client: expect %d, get %d", parcel.Client, gettingParcel.Client)
	}
	if gettingParcel.Status != parcel.Status {
		t.Errorf("dont match Status: expect %s, get %s", parcel.Status, gettingParcel.Status)
	}
	if gettingParcel.Address != parcel.Address {
		t.Errorf("dont match Address: expect %s, get %s", parcel.Address, gettingParcel.Address)
	}
	if gettingParcel.CreatedAt != parcel.CreatedAt {
		t.Errorf("dont match CreatedAt: expect %s, get %s", parcel.CreatedAt, gettingParcel.CreatedAt)
	}
	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД
	err = store.Delete(id)
	if err != nil {
		t.Fatalf("error with delete parcel^ %v", err)
	}
	_, err = store.Get(id)
	if err == nil {
		t.Fatalf("parcel being in data base after delete: %v", err)
	}
	if err != sql.ErrNoRows {
		t.Fatalf("expect error:sql.ErrNoRows, get: %v", err)
	}
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	if err != nil {
		t.Fatalf("error match with data base: %v", err)
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	if err != nil {
		t.Fatalf("error with add parcel: %v", err)
	}
	if id == 0 {
		t.Fatalf("id cant be 0")
	}
	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	if err != nil {
		t.Fatalf("error with change addres: %v", err)
	}
	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	getParcel, err := store.Get(id)
	if err != nil {
		t.Fatalf("error with get parcel after changing addres: %v", err)
	}
	if getParcel.Address != newAddress {
		t.Errorf("addres doesnt change: expect %s, get: %s", newAddress, getParcel.Address)
	}
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	if err != nil {
		t.Fatalf("error match with data base: %v", err)
	}
	defer db.Close()
	store := NewParcelStore(db)
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	parcel := getTestParcel()
	id, err := store.Add(parcel)
	if err != nil {
		t.Fatalf("error with add parcel: %v", err)
	}
	if id == 0 {
		t.Fatalf("id cant be 0")
	}
	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	newStatus := "sent"
	err = store.SetStatus(id, newStatus)
	if err != nil {
		t.Fatalf("error with set status: %v", err)
	}
	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	gettingParcel, err := store.Get(id)
	if err != nil {
		t.Fatalf("error with get parcel after changing status: %v", err)
	}
	if gettingParcel.Status != newStatus {
		t.Errorf("status doesnt change: expect %s get %s", newStatus, gettingParcel.Status)
	}
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	if err != nil {
		t.Fatalf("error match with data base: %v", err)
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i]) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		if err != nil {
			t.Fatalf("error with add parcel: %v", err)
		}
		if id == 0 {
			t.Fatalf("id cant be 0")
		}
		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client) // получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	if err != nil {
		t.Fatalf("error with get client: %v", err)
	}
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	if len(storedParcels) != len(parcels) {
		t.Fatalf("dont matching quanity parcels: expect %d,get %d", len(parcels), len(storedParcels))
	}
	// check
	for _, parcel := range storedParcels {
		expectParcel, res := parcelMap[parcel.Number]
		if !res {
			t.Fatalf("in data base finding a parcel with id %d which doesnt be in send test", parcel.Number)
		}
		if parcel.Client != expectParcel.Client {
			t.Errorf("for parcel %d doesnt match Client: expect %d, get %d", parcel.Number, expectParcel.Client, parcel.Client)
		}
		if parcel.Status != expectParcel.Status {
			t.Errorf("for parcel %d doesnt match Status: expect %s, get %s", parcel.Number, expectParcel.Status, parcel.Status)
		}
		if parcel.Address != expectParcel.Address {
			t.Errorf("for parcel %d doesnt match Address: expect %s, get %s", parcel.Number, expectParcel.Address, parcel.Address)
		}
		if parcel.CreatedAt != expectParcel.CreatedAt {
			t.Errorf("for parcel %d doesnt match CreatedAt: expect %s, get %s", parcel.Number, expectParcel.CreatedAt, parcel.CreatedAt)
		}
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

// Entry représente une entrée de tirage de loto.
type Entry struct {
	AnneeNumeroDeTirage string `json:"annee_numero_de_tirage"`
	Boule1             int    `json:"boule_1"`
	Boule2             int    `json:"boule_2"`
	Boule3             int    `json:"boule_3"`
	Boule4             int    `json:"boule_4"`
	Boule5             int    `json:"boule_5"`
	DateDeTirage       string `json:"date_de_tirage"`
	NumeroChance       int    `json:"numero_chance"`
}

// RespBlock représente la réponse de l'API contenant une liste d'entrées et un compte total.
type RespBlock struct {
	Results     []Entry `json:"results"`
	TotalCount  int    `json:"total_count"`
}

// Data représente les données statistiques calculées à partir des entrées de tirage.
type Data struct {
	BallAverage      [49]float64 `json:"ball_average"`
	BallCount        [49]int     `json:"ball_count"`
	ChanceBallCount  [11]int     `json:"chance_ball_count"`
	DrawingCount     int         `json:"drawing_count"`
	LastDate         string      `json:"last_date"`
}

// check vérifie s'il y a une erreur et panique si c'est le cas.
func check(e error) {
	if e != nil {
		panic(e)
	}
}

// get récupère les données de l'API pour un offset et un nombre d'entrées donnés.
func get(offset int, count int) *RespBlock {
	resp, err := http.Get("https://data.opendatasoft.com/api/explore/v2.1/catalog/datasets/resultats-loto-2019-a-aujourd-hui@agrall/records?order_by=date_de_tirage%20Desc&limit=" + strconv.Itoa(count) + "&offset=" + strconv.Itoa(offset))
	check(err)
	defer resp.Body.Close()
	fmt.Println("Response status:", resp.Status)

	var result RespBlock
	err = json.NewDecoder(resp.Body).Decode(&result)
	check(err)
	return &result
}

// register met à jour les compteurs de boules et de numéro chance dans les données statistiques.
func register(result []Entry, dat *Data) {
	for _, e := range result {
		dat.BallCount[e.Boule1-1] += 1
		dat.BallCount[e.Boule2-1] += 1
		dat.BallCount[e.Boule3-1] += 1
		dat.BallCount[e.Boule4-1] += 1
		dat.BallCount[e.Boule5-1] += 1
		dat.ChanceBallCount[e.NumeroChance] += 1
	}
}

// stat calcule les statistiques pour les tirages et met à jour le fichier de données.
func stat(file string, global bool) {
	var index int
	var limit int = 100
	var dat *Data
	var newTotalCount int

	if global {
		dat = read("data1.json")
		index = dat.DrawingCount
		newTotalCount = get(0, 0).TotalCount
		for index != newTotalCount {
			limit = min(100, newTotalCount-index)
			resp := get(index, limit).Results
			register(resp, dat)
			index += limit
		}
	} else {
		dat = read("data.json")
		resp := get(0, 100).Results
		register(resp, dat)
		newTotalCount = 100
	}

	ballCount := ballCount(dat.BallCount[:])
	for i, e := range dat.BallCount {
		dat.BallAverage[i] = float64(e) / float64(ballCount)
	}
	dat.DrawingCount = newTotalCount
	write(dat, file)
}

// read lit un fichier JSON et retourne les données statistiques.
func read(file string) *Data {
	dat, err := os.ReadFile(file)
	check(err)
	fmt.Println(string(dat))

	var result Data
	err = json.Unmarshal(dat, &result)
	check(err)
	fmt.Println(result)
	return &result
}

// write écrit les données statistiques dans un fichier JSON.
func write(dat *Data, file string) {
	text, err := json.Marshal(*dat)
	check(err)
	err = os.WriteFile(file, text, 0644)
	check(err)
}

// ballCount compte le nombre de boules dans une liste.
func ballCount(list []int) int {
	var count int
	for _,e := range list {
		count += e
	}
	return count
}

// min retourne le plus petit des deux entiers.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	stat("data1.json", false)
}

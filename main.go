package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/disintegration/imaging"
)

type Colour struct {
	Name string
	R, G, B int
}

var colours = []Colour{
	{"Red", 255, 0, 0},
	{"Green", 0, 255, 0},
	{"Blue", 0, 0, 255},
	{"Yellow", 255, 255, 0},
	{"Cyan", 0, 255, 255},
	{"Magenta", 255, 0, 255},
	{"Black", 0, 0, 0},
	{"White", 255, 255, 255},
	{"Orange", 255, 165, 0},
	{"Purple", 128, 0, 128},
	{"Pink", 255, 192, 203},
	{"Brown", 165, 42, 42},
}

func main() {
	fmt.Println("Starting server...")

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/detect", detectHandler)
	http.HandleFunc("/upload", uploadHandler)
	http.HandleFunc("/get_colour", getColourHandler)

	fmt.Println("Server starting on :8084")
	log.Fatal(http.ListenAndServe(":8084", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Printf("Template parse error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, colours)
	if err != nil {
		log.Printf("Template execute error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func detectHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rStr := r.FormValue("r")
	gStr := r.FormValue("g")
	bStr := r.FormValue("b")

	rv, err := strconv.Atoi(rStr)
	if err != nil {
		http.Error(w, "Invalid r", http.StatusBadRequest)
		return
	}
	gv, err := strconv.Atoi(gStr)
	if err != nil {
		http.Error(w, "Invalid g", http.StatusBadRequest)
		return
	}
	bv, err := strconv.Atoi(bStr)
	if err != nil {
		http.Error(w, "Invalid b", http.StatusBadRequest)
		return
	}

	closest, dist := findClosestColour(rv, gv, bv)
	response := map[string]interface{}{
		"name":     closest.Name,
		"distance": dist,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func findClosestColour(r, g, b int) (Colour, float64) {
	var closest Colour
	minDist := math.Inf(1)
	for _, col := range colours {
		dist := colourDistance(r, g, b, col.R, col.G, col.B)
		if dist < minDist {
			minDist = dist
			closest = col
		}
	}
	return closest, minDist
}

func findColourByName(name string) Colour {
	for _, col := range colours {
		if col.Name == name {
			return col
		}
	}
	return Colour{}
}

func colourDistance(r1, g1, b1, r2, g2, b2 int) float64 {
	dr := float64(r1 - r2)
	dg := float64(g1 - g2)
	db := float64(b1 - b2)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Check file type
	if !strings.HasSuffix(strings.ToLower(header.Filename), ".jpg") &&
		!strings.HasSuffix(strings.ToLower(header.Filename), ".png") &&
		!strings.HasSuffix(strings.ToLower(header.Filename), ".jpeg") {
		http.Error(w, "Invalid file type", http.StatusBadRequest)
		return
	}

	// Save file
	filename := fmt.Sprintf("upload_%d%s", os.Getpid(), filepath.Ext(header.Filename))
	path := filepath.Join("static", "uploads", filename)
	out, err := os.Create(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer out.Close()
	io.Copy(out, file)

	// Process image
	dominantColours, colourCount := extractDominantColours(path)

	response := map[string]interface{}{
		"image_url":         "/static/uploads/" + filename,
		"image_path":        filename,
		"dominant_colours":  dominantColours,
		"colour_count":      colourCount,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func getColourHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	imagePath := r.FormValue("image")
	xStr := r.FormValue("x")
	yStr := r.FormValue("y")

	x, err := strconv.Atoi(xStr)
	if err != nil {
		http.Error(w, "Invalid x", http.StatusBadRequest)
		return
	}
	y, err := strconv.Atoi(yStr)
	if err != nil {
		http.Error(w, "Invalid y", http.StatusBadRequest)
		return
	}

	path := filepath.Join("static", "uploads", imagePath)
	img, err := imaging.Open(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if x < 0 || x >= img.Bounds().Dx() || y < 0 || y >= img.Bounds().Dy() {
		http.Error(w, "Out of bounds", http.StatusBadRequest)
		return
	}

	c := img.At(x, y)
	rgba := color.RGBAModel.Convert(c).(color.RGBA)

	closest, dist := findClosestColour(int(rgba.R), int(rgba.G), int(rgba.B))

	response := map[string]interface{}{
		"name":     closest.Name,
		"r":        rgba.R,
		"g":        rgba.G,
		"b":        rgba.B,
		"distance": dist,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type colourCount struct {
	Colour color.RGBA
	Count  int
}

func extractDominantColours(path string) ([]map[string]interface{}, int) {
	img, err := imaging.Open(path)
	if err != nil {
		return []map[string]interface{}{}, 0
	}

	// Resize to 100x100 for faster processing
	img = imaging.Resize(img, 100, 100, imaging.Lanczos)

	counts := make(map[color.RGBA]int)
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			counts[c]++
		}
	}

	var cc []colourCount
	for col, cnt := range counts {
		cc = append(cc, colourCount{Colour: col, Count: cnt})
	}

	sort.Slice(cc, func(i, j int) bool {
		return cc[i].Count > cc[j].Count
	})

	dominant := []map[string]interface{}{}
	num := len(cc)
	if num > 10 {
		num = 10
	}
	for i := 0; i < num; i++ {
		closest, _ := findClosestColour(int(cc[i].Colour.R), int(cc[i].Colour.G), int(cc[i].Colour.B))
		dominant = append(dominant, map[string]interface{}{
			"name":  closest.Name,
			"r":     closest.R,
			"g":     closest.G,
			"b":     closest.B,
			"count": cc[i].Count,
		})
	}

	return dominant, len(counts)
}
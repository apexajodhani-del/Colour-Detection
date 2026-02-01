# AI Colour Detection Web App

This is a Golang-based web application for real-time AI colour detection with image upload capabilities. The app features a black and light blue theme and includes multiple sections such as a hero area, colour selection module, image upload for advanced detection, explanations, and more.

## Features

- **Interactive Colour Selection**: Click on displayed colours to detect the closest match.
- **Image Upload and Analysis**: Upload images to extract dominant colours, count them, and identify colours at specific points (e.g., shirt, pant, tree).
- **Real-Time Prediction**: Backend calculates colour distance and returns predictions instantly.
- **Educational Sections**: Learn how the algorithm works, use cases, and more.
- **Responsive Design**: Clean UI with black and light blue theme.

## Setup

1. Ensure Go is installed.
2. Run `go mod tidy` to install dependencies.
3. Start the server: `go run main.go`
4. Open `http://localhost:8080` in your browser.

## Algorithm

- Uses Euclidean distance in RGB space to find the closest colour from a predefined palette.
- For images: Resizes to 100x100, counts pixel colours, extracts top 5 dominant colours by frequency.
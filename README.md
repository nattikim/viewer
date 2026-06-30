# Cars Viewer

Authors: [Natalia Kim](https://gitea.kood.tech/natkim) and [Ruslan Aleev](https://gitea.kood.tech/ruslanaleev)

**Cars Viewer** is a website that showcases information about different car models, their specifications, manufacturers, and more. The data is fetched from the **Cars API**.

_Note: Port `8080` is reserved for the web server. The API must run on port `3000`._

## Installation

You need Go version 1.26.2 or higher.

Clone the repository:

```bash
git clone https://github.com/nattikim/viewer.git
cd viewer
```

## Usage

Run:

```bash
go run ./cmd/cars-viewer
```

or build and run:

```bash
go build ./cmd/cars-viewer
./cars-viewer
```

and browse to `http://localhost:8080`

## Features

- **Concurrent API Fetching**: Connects with the Cars API asynchronously using Go routines, channels and WaitGroups to load models, manufacturers, and categories concurrently.
- **Panic Handling**: Safely intercepts backend panics and serves a styled `HTTP 500` page to maintain user experience during unexpected outages.
- **Advanced Filtering Search**: Search cars dynamically using numerous parameters including brand, category, transmission type, drivetrain, and year.
- **Pagination Engine**: Paginate through large queries while persisting advanced filter states.
- **Database Statistics**: The home page features an interactive dashboard detailing total model counts, category distribution, and newest/oldest models.
- **Favorites System**: Save favorite cars across sessions utilizing synchronized `LocalStorage` and secure Server cookies.
- **Side-by-Side Comparisons**: Select up to 4 different cars to compare their specifications.
- **Personalized Recommendations**: Provides dynamically rendered car recommendations on the home page based on your last viewed car category.

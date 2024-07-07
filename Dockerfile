# Utiliser l'image de base de Golang avec la version 1.21
FROM golang:1.21

# Mettre en place le répertoire de travail à l'intérieur du conteneur
WORKDIR /app

# Copier les fichiers nécessaires dans le conteneur
COPY cmd/main.go .
COPY go.mod .
COPY go.sum .
COPY . .

# Afficher le contenu du répertoire de travail pour le débogage
RUN ls -al

# Télécharger les dépendances du module Go
RUN go mod download

# Compiler l'application Go
RUN go build -o forum .

# Commande par défaut à exécuter lorsque le conteneur démarre
CMD ["./forum"]

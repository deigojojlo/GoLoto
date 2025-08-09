Analyseur de Résultats de Loto

Ce projet est un outil en Go pour récupérer et analyser les résultats du loto à partir d'une API publique. Il calcule des statistiques sur les numéros tirés et les numéros chance.

Table des matières

- Installation
- Utilisation
- Structure du Projet

Installation

Pour utiliser ce projet, vous devez avoir Go installé sur votre machine. Suivez ces étapes pour configurer le projet :

1. Clonez le dépôt sur votre machine locale :
git clone https://github.com/deigojojlo/GoLoto.git

2. Accédez au répertoire du projet :
cd GoLoto

Utilisation

Pour exécuter l'analyseur de résultats de loto, utilisez la commande suivante :
go run GoLoto.go

Exemple de sortie

Le programme va récupérer les données des tirages récents, calculer les statistiques et sauvegarder les résultats dans un fichier JSON.

Structure du Projet

Voici un aperçu des fichiers et répertoires principaux du projet :

- main.go : Le point d'entrée du programme. Il contient la logique principale pour récupérer les données et calculer les statistiques.
- data.json : Fichier JSON utilisé pour initialiser les données statistiques calculées.

Fonctions principales

- get(offset int, count int) *RespBlock : Récupère les données de l'API pour un offset et un nombre d'entrées donnés.
- register(result []Entry, dat *Data) : Met à jour les compteurs de boules et de numéro chance dans les données statistiques.
- stat(file string, global bool) : Calcule les statistiques pour les tirages et met à jour le fichier de données.
- read(file string) *Data : Lit un fichier JSON et retourne les données statistiques.
- write(dat *Data, file string) : Écrit les données statistiques dans un fichier JSON.
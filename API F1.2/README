# 🏎️ API F1 - Site Web Formule 1

Un site web moderne et élégant pour explorer le monde de la Formule 1, utilisant l'API OpenF1 pour des données temps réel.

## 📋 Description

Ce projet est une application web développée en Go qui fournit une interface utilisateur intuitive pour consulter :
- La liste complète des pilotes F1 avec leurs informations détaillées
- Le calendrier des courses de la saison
- Les classements et résultats des pilotes
- Un système de favoris personnels

## ✨ Fonctionnalités

### 🏁 Pilotes
- **Liste complète** : Tous les pilotes de la saison actuelle
- **Informations détaillées** : Photos, équipes, numéros de course
- **Filtres avancés** :
  - Recherche par nom ou équipe
  - Filtrage par équipe
- **Détails individuels** : Page dédiée pour chaque pilote

### 📅 Calendrier
- **Courses de la saison** : Calendrier complet 2024
- **Informations détaillées** : Dates, circuits, pays, emplacements

### 🏆 Classement
- **Résultats en temps réel** : Positions des pilotes
- **Filtres** : Par position et date
- **Données précises** : Numéros de pilotes et dates

### ⭐ Favoris
- **Gestion personnelle** : Ajouter/supprimer des pilotes favoris
- **Stockage local** : Persistance des favoris
- **Interface intuitive** : Boutons d'ajout/suppression

### 🎨 Design
- **Interface moderne** : Design professionnel avec thème F1
- **Responsive** : Adapté mobile et desktop
- **Animations** : Effets visuels fluides
- **Navigation** : Menu cohérent sur toutes les pages

## 🚀 Installation

### Prérequis
- **Go** : Version 1.19 ou supérieure
- **Navigateur web** : Chrome, Firefox, Safari, Edge

### Étapes d'installation

1. **Cloner le repository**
   ```bash
   git clone <url-du-repo>
   cd api-f1
   ```

2. **Lancer l'application**
   ```bash
   cd src
   go run main.go
   ```

3. **Accéder au site**
   Ouvrez votre navigateur et allez sur : `http://localhost:8080`

## 📖 Utilisation

### Navigation
- **Accueil** (`/`) : Page d'accueil avec aperçu des sections
- **Pilotes** (`/drivers`) : Liste et recherche des pilotes
- **Calendrier** (`/calendrier`) : Calendrier des courses
- **Classement** (`/results`) : Résultats des pilotes
- **Favoris** (`/favoris`) : Gestion des pilotes favoris

### Filtres et Recherche
- **Pilotes** : Utilisez la barre de recherche et le menu déroulant des équipes
- **Classement** : Filtrez par position (1-20) et date (YYYY-MM-DD)

### Gestion des Favoris
- Cliquez sur "⭐ Ajouter aux favoris" sur la page d'un pilote
- Consultez vos favoris dans la section dédiée
- Supprimez des favoris avec le bouton "❌ Supprimer"

## 🏗️ Architecture du Projet

```
api-f1/
├── assets/
│   └── css/
│       └── style.css          # Styles CSS professionnels
├── src/
│   ├── controllers/           # Contrôleurs HTTP
│   │   ├── calendrier.controllers.go
│   │   ├── drivers.controllers.go
│   │   ├── favoris.controllers.go
│   │   ├── home.controllers.go
│   │   ├── info.drivers.controllers.go
│   │   └── results.controllers.go
│   ├── helper/
│   │   └── templates.helper.go
│   ├── routes/                # Définition des routes
│   │   ├── calendrier.routes.go
│   │   ├── drivers.routes.go
│   │   ├── favoris.routes.go
│   │   ├── info.drivers.routes.go
│   │   ├── main.routes.go
│   │   └── results.routes.go
│   ├── services/              # Services API
│   │   ├── calendrier.services.go
│   │   ├── drivers.services.go
│   │   ├── favoris.services.go
│   │   ├── info.drivers.services.go
│   │   └── results.services.go
│   ├── main.go                # Point d'entrée
│   └── go.mod                 # Dépendances Go
└── templates/                 # Templates HTML
    ├── calendrier.html
    ├── drivers_info.html
    ├── error.html
    ├── favoris.html
    ├── home.html
    ├── list_drivers.html
    └── results_classement.html
```

## 🛠️ Technologies Utilisées

- **Backend** : Go (Golang)
- **Frontend** : HTML5, CSS3, Templates Go
- **API** : OpenF1 API (https://api.openf1.org)
- **Serveur** : HTTP natif Go
- **Polices** : Google Fonts (Montserrat)
- **Icons** : Emojis Unicode

## 📡 API Utilisée

Le projet utilise l'**API OpenF1** pour récupérer les données :

- **Pilotes** : `https://api.openf1.org/v1/drivers?session_key=latest`
- **Calendrier** : `https://api.openf1.org/v1/sessions?year=2024`
- **Résultats** : `https://api.openf1.org/v1/position?session_key=latest`

## 🔧 Configuration

### Variables d'environnement
Aucune variable d'environnement requise - l'application utilise des chemins relatifs.

### Ports
- **Développement** : `localhost:8080`
- **Production** : Configurable dans `main.go`

## 🐛 Gestion des Erreurs

- **Page d'erreur personnalisée** : Affichée en cas de problème API
- **Logs détaillés** : Messages d'erreur dans la console
- **Redirections** : Gestion des URLs invalides

## 📱 Responsive Design

Le site est entièrement responsive et s'adapte à :
- **Desktop** : Interface complète avec toutes les fonctionnalités
- **Tablette** : Layout adapté avec menus déroulants
- **Mobile** : Interface optimisée pour petits écrans

## 🚀 Déploiement

### En local
```bash
cd src
go run main.go
```

### En production
1. Compiler l'application :
   ```bash
   go build -o api-f1 src/main.go
   ```

2. Lancer l'exécutable :
   ```bash
   ./api-f1
   ```

## 🤝 Contribution

1. Fork le projet
2. Créer une branche feature (`git checkout -b feature/AmazingFeature`)
3. Commit vos changements (`git commit -m 'Add some AmazingFeature'`)
4. Push vers la branche (`git push origin feature/AmazingFeature`)
5. Ouvrir une Pull Request

## 📄 Licence

Ce projet est sous licence MIT - voir le fichier [LICENSE](LICENSE) pour plus de détails.

## 👥 Auteur

**Luca B.** - *Développeur principal*

## 🙏 Remerciements

- **OpenF1** pour l'API gratuite
- **Formula 1** pour les données officielles
- **Communauté Go** pour l'écosystème robuste

---

⭐ **N'hésitez pas à mettre une étoile si ce projet vous plaît !**</content>
<parameter name="filePath">c:\Users\lucab\OneDrive\Desktop\API F1.2\README.md

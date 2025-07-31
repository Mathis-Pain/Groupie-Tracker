# Groupie-Tracker

## Objectif du Projet

Groupie-Tracker est un programme Go qui vise à construire une application web pour afficher des informations sur des groupes et artistes de musique. Le projet consiste à récupérer et manipuler des données provenant d'une API fournie, puis à les présenter de manière conviviale sur un site web. L'accent est mis sur la visualisation des données et l'implémentation d'une interaction client-serveur.

## Contexte de l'API

L'API fournie est composée de quatre parties interconnectées :

- **`artists`**: Contient des informations essentielles sur les groupes et artistes (noms, images, année de début d'activité, date du premier album, membres).
- **`locations`**: Fournit les lieux des concerts passés et/ou à venir.
- **`dates`**: Contient les dates des concerts passés et/ou à venir.
- **`relation`**: Établit les liens entre les données des autres parties (`artists`, `dates`, et `locations`).

## Fonctionnalités Attendues

Le projet Groupie-Tracker doit implémenter les fonctionnalités suivantes :

1.  **Affichage des Informations des Groupes/Artistes**: Création d'un site web convivial affichant les informations des groupes et artistes à travers diverses visualisations de données (par exemple : blocs, cartes, tableaux, listes, pages, graphiques, etc.). La méthode de présentation est laissée à la discrétion du développeur.
2.  **Implémentation d'un Événement Client-Serveur**: Conception et mise en œuvre d'une fonctionnalité de votre choix qui déclenche une action nécessitant une communication avec le serveur pour recevoir des informations (requête-réponse). Cet événement peut être déclenché par une action du client, le temps ou tout autre facteur.

## Technologies Utilisées

- **Backend**: Go (langage de programmation)
- **Frontend**: HTML (pour la structure des pages web)
- **Communication**: Manipulation de données JSON (pour l'API)

## Instructions et Bonnes Pratiques

- Le backend doit impérativement être écrit en **Go**.
- Le site web et le serveur doivent être **robustes** et ne doivent pas planter en aucune circonstance.
- Toutes les pages du site doivent fonctionner correctement, et la gestion des erreurs doit être soigneusement implémentée.
- Le code doit adhérer aux **bonnes pratiques** de développement.
- Il est fortement recommandé d'inclure des **fichiers de test** pour le _unit testing_.
- Seuls les **packages standard de Go** sont autorisés.

## Apprentissages Clés

Ce projet offre l'opportunité d'approfondir les compétences dans les domaines suivants :

- Manipulation et stockage de données.
- Compréhension et utilisation des fichiers et du format JSON.
- Développement web avec HTML.
- Création et visualisation d'événements.
- Principes de communication Client-Serveur.

## Comment Lancer le Projet (Exemple)

Pour lancer le projet, assurez-vous d'avoir Go installé sur votre machine.

1.  **Cloner le dépôt :**

    git clone [URL_DE_VOTRE_DEPOT]
    cd groupie-tracker

2.  **Lancer le serveur Go :**

    `go run main.go`

3.  **Accéder à l'application :**
    Ouvrez votre navigateur et naviguez vers `http://localhost:5080`

## Structure du Projet (Exemple Suggéré)

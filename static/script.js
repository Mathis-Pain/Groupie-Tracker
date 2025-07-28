// Fonction pour l'affichage de la valeur des sliders dans les filtres de recherche
var slideryear = document.getElementById("filteryear");
var resultyear = document.getElementById("selectedyear");
resultyear.innerHTML = slideryear.value; // Display the default slider value

// Update the current slider value (each time you drag the slider handle)
slideryear.oninput = function() {
  resultyear.innerHTML = this.value;
}

var slideralbum = document.getElementById("filteralbum");
var resultalbum = document.getElementById("selectedalbum");
resultalbum.innerHTML = slideralbum.value; // Display the default slider value

// Update the current slider value (each time you drag the slider handle)
slideralbum.oninput = function() {
  resultalbum.innerHTML = this.value;
}

// Fonction pour l'affichage de la liste des artistes
// S'assure que les tickets contenant les informations ne dépassent pas hors de l'écran à droite

document.addEventListener('DOMContentLoaded', () => {
    // Récupère la liste des artistes dans des variables pour pouvoir agit dessus
    const container = document.getElementById('artistcontainer');
    const artists = document.querySelectorAll('.artist');

    // Calcule la position des éléments pour vérifier dans quelle direction les étendre
    const updateExpandDirection = () => {
        // Retire les class si la fonction a déjà été lancée précédemment pour pouvoir recalculer les positions 
        artists.forEach(artist => artist.classList.remove('switch-direction'));

        // Si la liste est vide, ferme la fonction
        if (artists.length === 0) return;

        // Récupère la largeur actuelle de la fenêtre
        const containerWidth = container.offsetWidth;

        // Récupère la largeur actuelle de l'espace entre deux éléments pour calculer le nombre d'éléments placés sur la ligne
        const computedStyle = window.getComputedStyle(container);
        const gap = parseFloat(computedStyle.getPropertyValue('gap')) || 0; // Conversion de la donnée CSS (string) en nombre

        // Récupère la largeur d'une case artiste
        const artistWidth = artists[0].offsetWidth;

        // Calcule le nombre d'artiste qui peuvent être placés sur une seule ligne dans la largeur de la fenêtre
        // Math.floor arrondit le résultat
        const itemsPerRow = Math.floor((containerWidth + gap) / (artistWidth + gap));
        
        // Boucle sdans la liste des artistes pour déterminer s'il faut ou non changer la direction de déroulement
        artists.forEach((artist, index) => {
                // Récupère la position et les dimensions de l'élément actuel et de son conteneur
                const artistRect = artist.getBoundingClientRect();
                const containerRect = container.getBoundingClientRect();
                
                // Calcule l'agrandissement (en pixels) du bloc artiste  (490px - 195px)
                const buffer = 50; // Marge d'erreur
                const expansionAmount = 490 - 195;

                // Détermine si l'élément actuel déborde de la page une fois agrandi
                if (artistRect.right + expansionAmount > containerRect.right - buffer) {
                    artist.classList.add('switch-direction');
            }
        });
    };

    // Appelle la fonction au chargement de la page
    updateExpandDirection();

    // Relance la fonction à chaque fois que la pahge est redimensionnée
    let resizeTimer; // Timer pour éviter de recharger la fonction trop souvent (protection contre les crash)
    window.addEventListener('resize', () => {
        clearTimeout(resizeTimer); 
        resizeTimer = setTimeout(updateExpandDirection, 100); 
    });
});
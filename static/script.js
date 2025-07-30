// ---------------------- Fonction pour la gestion des range dans la liste des filtres
// ---------- Création des variables pour influencer plus facilement les éléments
// Sliders
var slideryear = document.getElementById("filteryear");
var slideralbum = document.getElementById("filteralbum");

// Span contenant l'année
var resultyear = document.getElementById("selectedyear");
var resultalbum = document.getElementById("selectedalbum");

// -------------- Affichage de l'année à droite des range
// Valeur par défaut au chargement de la page
resultyear.innerHTML = slideryear.value;
resultalbum.innerHTML = slideralbum.value;

// Mise à jour de la valeur à chaque action sur les sliders
slideryear.oninput = function () {
  resultyear.innerHTML = this.value;
};

slideralbum.oninput = function () {
  resultalbum.innerHTML = this.value;
};

// ------------- Modification de l'apparence de la barre à chaque mouvement du slider
slideryear.addEventListener("input", (event) => {
  const tempyearValue = event.target.value;
  // Calcule le pourcentage correspondant à l'année sélectionnée pour placer correctement la couleur
  const progress =
    ((tempyearValue - slideryear.min) / (slideryear.max - slideryear.min)) *
    100;
  // Place la couleur
  slideryear.style.background = `linear-gradient(to right,  #7a2f00 ${progress}%, #daad6a ${progress}%)`;
});

slideralbum.addEventListener("input", (event) => {
  const tempalbumslideralbumValue = event.target.value;

  const progress =
    ((tempalbumslideralbumValue - slideralbum.min) /
      (slideralbum.max - slideralbum.min)) *
    100;

  slideralbum.style.background = `linear-gradient(to right,  #7a2f00 ${progress}%, #daad6a ${progress}%)`;
});

// ---------------------- Fonction pour l'affichage de la liste des artistes
// S'assure que les tickets contenant les informations ne dépassent pas hors de l'écran à droite
document.addEventListener("DOMContentLoaded", () => {
  // Récupère la liste des artistes dans des variables pour pouvoir agit dessus
  const container = document.getElementById("artistcontainer");
  const artists = document.querySelectorAll(".artist");

  // Calcule la position des éléments pour vérifier dans quelle direction les étendre
  const updateExpandDirection = () => {
    // Retire les class si la fonction a déjà été lancée précédemment pour pouvoir recalculer les positions
    artists.forEach((artist) => artist.classList.remove("switch-direction"));

    // Si la liste est vide, ferme la fonction
    if (artists.length === 0) return;

    // Récupère la largeur actuelle de la fenêtre
    const containerWidth = container.offsetWidth;

    // Récupère la largeur actuelle de l'espace entre deux éléments pour calculer le nombre d'éléments placés sur la ligne
    const computedStyle = window.getComputedStyle(container);
    const gap = parseFloat(computedStyle.getPropertyValue("gap")) || 0; // Conversion de la donnée CSS (string) en nombre

    // Récupère la largeur d'une case artiste
    const artistWidth = artists[0].offsetWidth;

    // Calcule le nombre d'artiste qui peuvent être placés sur une seule ligne dans la largeur de la fenêtre
    // Math.floor arrondit le résultat
    const itemsPerRow = Math.floor(
      (containerWidth + gap) / (artistWidth + gap)
    );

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
        artist.classList.add("switch-direction");
      }
    });
  };

  // Appelle la fonction au chargement de la page
  updateExpandDirection();

  // Relance la fonction à chaque fois que la pahge est redimensionnée
  let resizeTimer; // Timer pour éviter de recharger la fonction trop souvent (protection contre les crash)
  window.addEventListener("resize", () => {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(updateExpandDirection, 100);
  });
});

//----------------------Fonction pour permettre la suggestion de la searchbarre

document.addEventListener("DOMContentLoaded", function () {
  const searchInput = document.querySelector(".search");
  const suggestionsBox = document.getElementById("suggestions");

  suggestionsBox.style.display = "none";

  searchInput.addEventListener("input", () => {
    const query = searchInput.value.trim();

    if (query.length === 0) {
      suggestionsBox.innerHTML = "";
      suggestionsBox.style.display = "none";
      return;
    }

    fetch(`/suggest?q=${encodeURIComponent(query)}`)
      .then((response) => response.text()) // On récupère du HTML
      .then((html) => {
        suggestionsBox.innerHTML = html;

        if (html.trim() === "") {
          suggestionsBox.style.display = "none";
        } else {
          suggestionsBox.style.display = "block";

          // On ajoute le clic sur chaque suggestion
          suggestionsBox
            .querySelectorAll(".suggestion-item")
            .forEach((item) => {
              item.addEventListener("click", () => {
                const nameElement = item.querySelector("strong");
                if (nameElement) {
                  searchInput.value = nameElement.textContent.trim();
                } else {
                  searchInput.value = item.textContent.trim(); // fallback si pas de <strong>
                }
                suggestionsBox.innerHTML = "";
                suggestionsBox.style.display = "none";
              });
            });
        }
      })
      .catch((err) => {
        console.error("Erreur:", err);
        suggestionsBox.style.display = "none";
      });
  });

  // Fermer si clic ailleurs
  document.addEventListener("click", (e) => {
    if (!searchInput.contains(e.target) && !suggestionsBox.contains(e.target)) {
      suggestionsBox.style.display = "none";
    }
  });
});

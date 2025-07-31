  // ---------------------- Fonction pour la gestion des range dans la liste des filtres
document.addEventListener("DOMContentLoaded", () => {
  
  // Distance minimum de deux années pour éviter la superposition des sliders
  const minSep = 2; 

  function setupDualRangeSlider(dualRangeElement) {
  // ---------- Création des variables pour influencer plus facilement les éléments
  // Barre du slider
    const rangeSlider = dualRangeElement.querySelector(".range-slider");
    const rangeSelected = dualRangeElement.querySelector(".range-selected");
  // Minimum et maximum actuellement sélectionnés sur le slider
    const minInput = dualRangeElement.querySelector("input.min");
    const maxInput = dualRangeElement.querySelector("input.max");
  // Zone d'affichage des années sélectionnées
    const minYear = dualRangeElement.querySelector(".min-value");
    const maxYear = dualRangeElement.querySelector(".max-value");

    function updateSlider() {
      let minVal = parseInt(minInput.value);
      let maxVal = parseInt(maxInput.value);

      // S'assure que la distance minimum de 2 années entre les sliders est respectée
      if (maxVal - minVal < minSep) {
            if (minVal > maxVal - minSep) {
                minInput.value = maxVal - minSep;
            }
            if (maxVal < minVal + minSep) {
                maxInput.value = minVal + minSep;
            }

        // Puis change la valeur minimum et la valeur maximum en fonction des données entrées dans le slider
        minVal = parseInt(minInput.value);
        maxVal = parseInt(maxInput.value);
      }

      // Création des variables pour le minimum et le maximum afin de ne pas dépasser la limite (1965 - 2025)
      // Récupération de l'écart maximal entre les deux pour le calcul du pourcentage
      const minRange = parseInt(minInput.min);
      const maxRange = parseInt(minInput.max); 
      const totalRange = maxRange - minRange;

      // Calcule la zone sélectionnée pour l'affichae visuel dans la barre du slider
      const minPercentage = ((minVal - minRange) / totalRange) * 100;
      const maxPercentage = ((maxRange - maxVal) / totalRange) * 100;

      // Applique le style dans le css
      rangeSelected.style.left = minPercentage + "%";
      rangeSelected.style.right = maxPercentage + "%";

      // Inscrit les années sélectionnées dans les span
      minYear.textContent = minVal;
      maxYear.textContent = maxVal;
    }

    // ------------------ Fonction pour pouvoir sélectionner en cliquant directement sur la barre
    function handleTrackClick(e) {
      const sliderRect = rangeSlider.getBoundingClientRect();
      const clickX = e.clientX - sliderRect.left; 
      const trackWidth = sliderRect.width;

      // Calcule la valeur à sélectionnée par le clic
      const minRange = parseInt(minInput.min);
      const maxRange = parseInt(minInput.max);
      const totalRange = maxRange - minRange;

      const clickedValue = Math.round((clickX / trackWidth) * totalRange) + minRange;

      let minVal = parseInt(minInput.value);
      let maxVal = parseInt(maxInput.value);

      // Détermine s'il faut déplacer le minimum ou le maximum (selon lequel est le plus proche du clic)
      if (Math.abs(clickedValue - minVal) <= Math.abs(clickedValue - maxVal)) {
        minInput.value = Math.min(clickedValue, maxVal - minSep);
      } else {
        maxInput.value = Math.max(clickedValue, minVal + minSep);
      }


      // Dispatch an 'input' event to trigger the updateSlider function
      // This ensures all connected logic (like rangeSelected styling and value display)
      // is updated automatically.
      const event = new Event('input', { bubbles: true });
      minInput.dispatchEvent(event); // Dispatch on minInput, but maxInput would also work
                                    // if it's the one that moved.
                                    // A more robust solution might check which one actually changed.
    }

    // Mise en place des sliders au chargement de la page
    updateSlider();

    // ----- Met à jour le slider selon les actions de l'utilisateur
    minInput.addEventListener("input", updateSlider); // Déplacement du minimum
    maxInput.addEventListener("input", updateSlider); // Déplacement du maximum
    rangeSlider.addEventListener("click", handleTrackClick); // Clic sur la barre
  }

  // Sélectionne tous les double range de la page pour leur appliquer la fonction
  document.querySelectorAll(".dual-range").forEach(setupDualRangeSlider);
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

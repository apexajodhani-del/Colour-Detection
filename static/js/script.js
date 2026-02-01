const colours = [
    {Name: "Red", R: 255, G: 0, B: 0},
    {Name: "Green", R: 0, G: 255, B: 0},
    {Name: "Blue", R: 0, G: 0, B: 255},
    {Name: "Yellow", R: 255, G: 255, B: 0},
    {Name: "Cyan", R: 0, G: 255, B: 255},
    {Name: "Magenta", R: 255, G: 0, B: 255},
    {Name: "Black", R: 0, G: 0, B: 0},
    {Name: "White", R: 255, G: 255, B: 255},
    {Name: "Orange", R: 255, G: 165, B: 0},
    {Name: "Purple", R: 128, G: 0, B: 128},
    {Name: "Pink", R: 255, G: 192, B: 203},
    {Name: "Brown", R: 165, G: 42, B: 42},
];

document.addEventListener('DOMContentLoaded', function() {
    const colourBoxes = document.querySelectorAll('.colour-box');
    const prediction = document.getElementById('prediction');
    const chooseBtn = document.getElementById('choose-btn');
    const uploadBtn = document.getElementById('upload-btn');
    const fileInput = document.getElementById('file-input');
    const uploadedImage = document.getElementById('uploaded-image');
    const colourCount = document.getElementById('colour-count');
    let selectedFile = null;

    colourBoxes.forEach(box => {
        box.addEventListener('click', function() {
            const r = parseInt(this.dataset.r);
            const g = parseInt(this.dataset.g);
            const b = parseInt(this.dataset.b);

            // Show prediction
            fetch('/detect', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/x-www-form-urlencoded',
                },
                body: `r=${r}&g=${g}&b=${b}`
            })
            .then(response => response.json())
            .then(data => {
                prediction.textContent = `Predicted Colour: ${data.name} (Distance: ${data.distance.toFixed(2)})`;
                // Generate and show shades
                generateShades(r, g, b);
            })
            .catch(error => {
                console.error('Error:', error);
                prediction.textContent = 'Error detecting colour.';
            });
        });
    });

    function generateShades(baseR, baseG, baseB) {
        const shadesGrid = document.getElementById('shades-grid');
        shadesGrid.innerHTML = '';
        const shadesSection = document.getElementById('shades-section');
        shadesSection.style.display = 'block';

        // Generate 5 shades by scaling from 0.3 to 1.5
        for (let i = 0; i < 5; i++) {
            const factor = 0.3 + (i * 0.3);
            let r = Math.min(255, Math.max(0, Math.round(baseR * factor)));
            let g = Math.min(255, Math.max(0, Math.round(baseG * factor)));
            let b = Math.min(255, Math.max(0, Math.round(baseB * factor)));

            const shadeBox = document.createElement('div');
            shadeBox.className = 'shade-box';
            shadeBox.style.backgroundColor = `rgb(${r}, ${g}, ${b})`;
            shadeBox.textContent = `${r},${g},${b}`;
            shadeBox.addEventListener('click', function() {
                navigator.clipboard.writeText(`rgb(${r}, ${g}, ${b})`).then(() => {
                    alert(`Copied: rgb(${r}, ${g}, ${b})`);
                });
            });
            shadesGrid.appendChild(shadeBox);
        }
    }

    chooseBtn.addEventListener('click', function() {
        fileInput.click();
    });

    fileInput.addEventListener('change', function() {
        selectedFile = this.files[0];
        if (selectedFile) {
            const reader = new FileReader();
            reader.onload = function(e) {
                uploadedImage.src = e.target.result;
                uploadedImage.style.display = 'block';
                document.getElementById('click-instruction').style.display = 'none';
                // Clear previous results
                colourCount.textContent = '';
                document.getElementById('dominant-colours-grid').innerHTML = '';
                document.getElementById('object-colours-list').innerHTML = '';
            };
            reader.readAsDataURL(selectedFile);
        }
    });

    uploadBtn.addEventListener('click', function() {
        if (!selectedFile) {
            alert('Please choose an image first.');
            return;
        }
        const formData = new FormData();
        formData.append('image', selectedFile);

        fetch('/upload', {
            method: 'POST',
            body: formData
        })
        .then(response => response.json())
        .then(data => {
            // Reload the image from server
            uploadedImage.src = data.image_url;
            uploadedImage.style.display = 'block';
            document.getElementById('click-instruction').style.display = 'block';
            colourCount.textContent = `Total unique colours detected: ${data.colour_count}`;

            // Display dominant colours in grid with percentage
            const grid = document.getElementById('dominant-colours-grid');
            grid.innerHTML = '';
            const totalPixels = 100 * 100; // since resized to 100x100
            data.dominant_colours.forEach(colour => {
                const card = document.createElement('div');
                card.className = 'colour-card';
                const rgb = `rgb(${colour.r}, ${colour.g}, ${colour.b})`;
                const percentage = ((colour.count / totalPixels) * 100).toFixed(1);
                card.innerHTML = `
                    <div class="colour-swatch" style="background-color: ${rgb};"></div>
                    <strong>${colour.name}</strong>
                    <small>${percentage}%</small>
                `;
                grid.appendChild(card);
            });

            // Clear object colours
            document.getElementById('object-colours-list').innerHTML = '';

            // Add click handler for image
            uploadedImage.onclick = function(e) {
                const rect = uploadedImage.getBoundingClientRect();
                const x = e.clientX - rect.left;
                const y = e.clientY - rect.top;
                const scaleX = uploadedImage.naturalWidth / rect.width;
                const scaleY = uploadedImage.naturalHeight / rect.height;
                const actualX = Math.floor(x * scaleX);
                const actualY = Math.floor(y * scaleY);

                fetch('/get_colour', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/x-www-form-urlencoded',
                    },
                    body: `image=${data.image_path}&x=${actualX}&y=${actualY}`
                })
                .then(response => response.json())
                .then(colourData => {
                    const list = document.getElementById('object-colours-list');
                    const item = document.createElement('div');
                    item.className = 'colour-card';
                    item.innerHTML = `
                        <div class="colour-swatch" style="background-color: rgb(${colourData.r}, ${colourData.g}, ${colourData.b});"></div>
                        <strong>Point (${actualX}, ${actualY}): ${colourData.name}</strong>
                        <small>RGB: (${colourData.r}, ${colourData.g}, ${colourData.b}) | Distance: ${colourData.distance.toFixed(2)}</small>
                    `;
                    list.appendChild(item);
                })
                .catch(error => {
                    console.error('Error:', error);
                    alert('Error getting colour.');
                });
            };
        })
        .catch(error => {
            console.error('Error:', error);
            alert('Error uploading image.');
        });
    });
});
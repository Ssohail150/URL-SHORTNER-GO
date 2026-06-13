const resultDiv =
    document.getElementById("result");

async function shortenURL() {

    const input =
        document.getElementById(
            "urlInput"
        );

    const url = input.value.trim();

    if (!url) {
        alert("Please enter a URL");
        return;
    }

    try {

        const response =
            await fetch(
                "/api/v1/shorten",
                {
                    method: "POST",
                    headers: {
                        "Content-Type":
                            "application/json"
                    },
                    body: JSON.stringify({
                        url: url
                    })
                }
            );

        if (!response.ok) {
            throw new Error(
                "Failed to create short URL"
            );
        }

        const data =
            await response.json();

        resultDiv.innerHTML = `
            <div class="bg-gray-700 p-4 rounded-lg">

                <p class="mb-3">
                    Short URL Created:
                </p>

                <div class="flex gap-2">

                    <a
                        href="${data.short_url}"
                        target="_blank"
                        class="text-green-400 underline break-all">

                        ${data.short_url}

                    </a>

                    <button
                        onclick="copyURL('${data.short_url}')"
                        class="bg-blue-600 px-3 py-1 rounded">

                        Copy

                    </button>

                </div>

            </div>
        `;

        input.value = "";

        loadRecentURLs();

    } catch (err) {

        alert(err.message);

    }
}

function copyURL(url) {

    navigator.clipboard.writeText(url);

    alert("Copied to clipboard");
}

async function loadRecentURLs() {

    try {

        const response =
            await fetch(
                "/api/v1/urls"
            );

        const urls =
            await response.json();

        const tableBody =
            document.getElementById(
                "tableBody"
            );

        tableBody.innerHTML = "";

        urls.reverse();

        urls.forEach(url => {

            tableBody.innerHTML += `
                <tr class="border-b border-gray-700">

                    <td class="py-3">
                        <a
                            href="${url.original_url}"
                            target="_blank"
                            class="text-blue-400">

                            ${url.original_url}

                        </a>
                    </td>

                    <td class="py-3">

                        <a
                            href="/${url.short_code}"
                            target="_blank"
                            class="text-green-400">

                            ${url.short_code}

                        </a>

                    </td>

                    <td class="py-3">

                        ${url.clicks}

                    </td>

                </tr>
            `;
        });

    } catch (err) {

        console.error(err);

    }
}

document.addEventListener(
    "DOMContentLoaded",
    () => {

        loadRecentURLs();

        const btn =
            document.getElementById(
                "themeBtn"
            );

        btn.addEventListener(
            "click",
            () => {

                document.body.classList.toggle(
                    "bg-white"
                );

                document.body.classList.toggle(
                    "text-black"
                );

                document.body.classList.toggle(
                    "bg-gray-900"
                );

                document.body.classList.toggle(
                    "text-white"
                );

            }
        );

    }
);
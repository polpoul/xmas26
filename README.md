# xmas26
Service de Noël sur https://xmas26.vivalink.top. Connexion reprise de `sylvestre` : identité déclarée + empreinte navigateur (ce n'est pas une authentification).
Go + SQLite, front embarqué.
Dev : `go run ./cmd/server` puis http://localhost:8080
La page après connexion est dans `renderMain` (`cmd/server/web/app.js`).

## Tirage des figurines
1. Chaque personne s'identifie et tire un numéro.
2. L'organisateur ouvre `/orga.html` et révèle les figurines.
3. Chacun ouvre son paquet, puis peut proposer sa figurine ou en prendre une proposée.

Photos (jpg, png, webp ; une par figurine, le nom du fichier est le nom affiché) : jamais versionnées, le dépôt est public.
Sur le serveur : `docker cp figurines xmas26:/data/`. Code organisateur, créé au premier démarrage : `docker cp xmas26:/data/code-orga.txt . && cat code-orga.txt`.
Design system : `DESIGN.md` et `/design.html`.

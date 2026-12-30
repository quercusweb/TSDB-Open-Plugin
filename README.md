# Sous-titres TheSubtitleDB pour Silo et Jellyfin

This product uses the TSDB API but is not endorsed by or affiliated with TSDB. https://thesubtitledb.org
(Ajoutez cette mention à la page « À propos » de votre service. L'API est gratuite pour un usage non commercial.)

Limites sans clé : 500 téléchargements par heure et par IP. Clé facultative : https://thesubtitledb.org/account/keys

## Silo

Silo n'offre pas de capacité « fournisseur de sous-titres » aux plugins : celui-ci est une tâche
planifiée qui écrit `Film.fr.srt` à côté de la vidéo, sans jamais écraser un fichier.

1. Admin > Integrations > Plugins > Catalog > « Install from a file » : envoyez
   `tsdb-silo-linux-amd64` (ou `arm64` selon le serveur).
2. Réglages du plugin : dossiers médias **tels que vus dans le conteneur**, langues (`fr,en`).
3. Les médias doivent être montés en écriture (pas de `:ro` dans docker-compose).
4. Admin > Server > Scheduled Tasks > lancez la tâche, puis rescannez la bibliothèque.

Pour un premier essai, indiquez un seul dossier et un maximum de 5 téléchargements.

Limites : les pistes intégrées au MKV ne sont pas détectées (un `.srt` peut être ajouté en plus) ;
la synchronisation n'est pas garantie (pas de correspondance par empreinte), mais Silo peut
recaler un sous-titre sur l'audio à la première lecture.

Recompiler : `cd silo && go test ./... && CGO_ENABLED=0 go build -o dist/tsdb-silo-linux-amd64 .`

## Jellyfin

Installation depuis le dépôt (après la première version publiée) : Tableau de bord > Extensions >
Gérer les dépôts, ajoutez
`https://github.com/quercusweb/TSDB-Open-Plugin/releases/latest/download/manifest.json`,
installez « TheSubtitleDB » puis redémarrez. Versions 10.11 et 12.4.

Installation à la main (12.4) :

    docker run --rm -v "$PWD":/src -w /src mcr.microsoft.com/dotnet/sdk:10.0 \
      dotnet publish jellyfin/Jellyfin.Plugin.Tsdb -c Release -o out

Pour 10.11 : image `sdk:9.0` et `-p:JellyfinVersion=10.11.5 -p:PluginFramework=net9.0`.
Copiez `out/Jellyfin.Plugin.Tsdb.dll` dans `<config>/plugins/TheSubtitleDB/` et redémarrez.

Ensuite, dans chaque bibliothèque, activez « TheSubtitleDB » parmi les fournisseurs de
sous-titres et décochez « correspondance parfaite uniquement ».

## Publier une version

Actions > release > « Run workflow », saisissez la version (ex. `0.1.0`), ou poussez une
étiquette `vX.Y.Z`. Le workflow `release` construit les binaires Silo, les archives
Jellyfin et `manifest.json`. Le dépôt GitHub doit être public pour que Jellyfin les télécharge.

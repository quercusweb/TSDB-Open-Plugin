# Sous-titres TheSubtitleDB pour Silo et Jellyfin

This product uses the TSDB API but is not endorsed by or affiliated with TSDB. https://thesubtitledb.org
(Ajoutez cette mention à la page « À propos » de votre service. L'API est gratuite pour un usage non commercial.)

Limites sans clé : 500 téléchargements par heure et par IP. Clé facultative : https://thesubtitledb.org/account/keys

## Silo

Silo n'offre pas de capacité « fournisseur de sous-titres » aux plugins : celui-ci est une tâche
planifiée qui écrit `Film.fr.srt` à côté de la vidéo, sans jamais écraser un fichier.

1. Admin > installation manuelle d'un plugin : envoyez `silo/dist/tsdb-silo-linux-amd64`
   (ou `arm64` selon le serveur).
2. Réglages du plugin : dossiers médias **tels que vus dans le conteneur**, langues (`fr,en`).
3. Les médias doivent être montés en écriture (pas de `:ro` dans docker-compose).
4. Admin > Server > Scheduled Tasks > lancez la tâche, puis rescannez la bibliothèque.

Pour un premier essai, indiquez un seul dossier et un maximum de 5 téléchargements.

Limites : les pistes intégrées au MKV ne sont pas détectées (un `.srt` peut être ajouté en plus) ;
la synchronisation n'est pas garantie (pas de correspondance par empreinte).

Recompiler : `cd silo && go mod tidy && go test ./... && CGO_ENABLED=0 go build -o dist/tsdb-silo-linux-amd64 .`

## Jellyfin

Compiler (12.4 par défaut) :

    docker run --rm -v "$PWD":/src -w /src mcr.microsoft.com/dotnet/sdk:10.0 \
      dotnet publish jellyfin/Jellyfin.Plugin.Tsdb -c Release -o out

Pour Jellyfin 10.11 : ajoutez `-p:JellyfinVersion=10.11.5 -p:PluginFramework=net9.0`
(la version doit correspondre à celle du serveur).

Copiez `out/Jellyfin.Plugin.Tsdb.dll` dans `<config>/plugins/TheSubtitleDB/`, redémarrez, puis
activez « TheSubtitleDB » dans les fournisseurs de sous-titres de la bibliothèque.
L'option « correspondance parfaite uniquement » doit être décochée.

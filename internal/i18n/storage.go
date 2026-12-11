package i18n

import (
	"errors"
	"fmt"
	"os"

	"github.com/benabot/clisati/internal/storage"
	"github.com/benabot/clisati/internal/xdg"
)

// StorageCause translates stable refusal categories without rendering file
// contents or parser details. The path, when needed, is quoted by the caller.
func (c Catalog) StorageCause(err error) string {
	if path, ok := err.(*os.PathError); ok {
		return c.StoragePath(path.Path, path.Err)
	}
	return c.storageCause(err, false)
}

func (c Catalog) DataDirectoriesCoexist(current, legacy string) string {
	if c.french {
		return fmt.Sprintf("Clisati utilise %q par défaut. Le dossier historique %q existe aussi. Pour consulter son historique, indique son fichier progress.json avec --progress.", current, legacy)
	}
	return fmt.Sprintf("Clisati uses %q by default. The historical directory %q also exists. To view its history, pass its progress.json file with --progress.", current, legacy)
}

func (c Catalog) storageCause(err error, filesystem bool) string {
	switch {
	case storage.WasPublished(err):
		if c.french {
			return "fichier enregistré, mais le nettoyage du lien temporaire a échoué"
		}
		return "file saved, but temporary link cleanup failed"
	case errors.Is(err, storage.ErrUncertain):
		if c.french {
			return "enregistrement incertain, relance l’application et vérifie les données sur le disque"
		}
		return "save could not be verified; restart the application and check the saved data"
	case errors.Is(err, storage.ErrFormat):
		if c.french {
			return "format du fichier étranger, ambigu, invalide ou incompatible"
		}
		return "file format is not recognized or is incompatible"
	case errors.Is(err, storage.ErrTooLarge):
		if c.french {
			return "le fichier dépasse la limite de taille du stockage"
		}
		return "file exceeds the storage size limit"
	case errors.Is(err, storage.ErrTarget):
		if c.french {
			return "un fichier ordinaire à lien unique est requis"
		}
		return "expected a regular file with one link"
	case errors.Is(err, storage.ErrCollision):
		return c.Diagnostic(ProgressCollision, "", "")
	case errors.Is(err, storage.ErrChanged):
		if c.french {
			return "la destination a changé sur le disque, recharge le fichier avant de réessayer"
		}
		return "destination changed on disk; reload before saving"
	case errors.Is(err, storage.ErrUnavailable):
		if c.french {
			return "le stockage sécurisé est indisponible sur cette plateforme"
		}
		return "secure storage is unavailable on this platform"
	case errors.Is(err, xdg.ErrDataHome):
		if c.french {
			return "définis XDG_DATA_HOME ou HOME sur un chemin absolu"
		}
		return "set XDG_DATA_HOME or HOME to an absolute path"
	case errors.Is(err, xdg.ErrDataDirectory):
		if c.french {
			return "un répertoire de données est requis"
		}
		return "expected a data directory"
	case errors.Is(err, xdg.ErrBrokenDataLink):
		if c.french {
			return "la cible du lien symbolique du répertoire de données est introuvable"
		}
		return "data directory symlink target does not exist"
	case errors.Is(err, xdg.ErrSharedDataDirectory):
		if c.french {
			return "clisati et cli-drill désignent le même répertoire de données"
		}
		return "clisati and cli-drill refer to the same data directory"
	case errors.Is(err, storage.ErrCounterLimit):
		if c.french {
			return "le compteur de tentatives du chapitre a atteint sa limite"
		}
		return "the chapter attempt counter has reached its limit"
	case errors.Is(err, storage.ErrMetadata):
		if c.french {
			return "les permissions ou le propriétaire du fichier ne peuvent pas être préservés"
		}
		return "file permissions or ownership cannot be preserved"
	case errors.Is(err, os.ErrPermission):
		if c.french {
			return "permissions insuffisantes pour accéder au fichier"
		}
		return "insufficient permission to access the file"
	default:
		if filesystem {
			if c.french {
				return "erreur d’accès ou de persistance du stockage"
			}
			return "storage access or persistence error"
		}
		return TerminalValue(err.Error())
	}
}

func (c Catalog) StoragePath(path string, err error) string {
	return fmt.Sprintf("%q: %s", path, c.storageCause(err, true))
}

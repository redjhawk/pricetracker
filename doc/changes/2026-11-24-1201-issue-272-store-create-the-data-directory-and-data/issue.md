# Issue #272 Store: create the data directory and database files readable by the service user only

**Problem:** `store.Open` (`internal/store/store.go`) creates the data directory with mode `0750`, and the SQLite files get the default mode. The database holds password hashes, the Claude token and the LeBoncoin session, so other accounts of the service user's group can read them.

**Suggested work:** Create the data directory with `0700` and make sure the SQLite database files (including the `-wal` and `-shm` files) are `0600`. Tighten the modes of an existing data directory and database at start-up as well. Mention the modes in `deploy/README.md`.


## Comments by trusted authors

### redjhawk at 2026-12-25T23:37:49Z

Respuesta a la pregunta 1: opción a). Si no se puede poner la carpeta de datos en `0700` o un fichero de la base de datos en `0600`, el programa no arranca: termina con un error que indica la ruta y sus permisos actuales. Vale para el servidor, el modo de desarrollo y el comando `admin-password`.


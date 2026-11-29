# The history is empty and the panel says it was set aside

## Symptom

The panel opens with no cards and says "The history could not be decrypted and
was set aside; a new one has started." The data folder,
`~/Library/Application Support/wklejam/`, holds
`wklejam.db.unreadable-<YYYYMMDD-HHMMSS>` (perhaps with `-wal` and `-shm` files
of the same name) and `images.unreadable-<YYYYMMDD-HHMMSS>/`, or only the
`images` folder.

A related case: wklejam quits at launch, and run from a terminal
(`~/Applications/Wklejam.app/Contents/MacOS/wklejam`) it prints an error about
the Keychain item "pl.tallica.wklejam" (account "database") that says it
`holds N bytes, not a 32-byte key`.

## Cause

The history is encrypted with a key in the login Keychain, a generic password
with service `pl.tallica.wklejam` and account `database`, named `Wklejam`
([SECURITY.md](../../SECURITY.md#exposure)). At launch the key was missing or
did not decrypt `wklejam.db`: the item was deleted in Keychain Access, the login
keychain was reset, or the data folder was restored or copied without the
Keychain item that goes with it. The item is kept for this Mac only, so it may
not move to another Mac with a migration or a backup (to verify).

A history from a build before encryption is set aside the same way: it is not
encrypted, so no key opens it. Its set-aside files hold the old history in
plaintext.

An `images` folder that holds files beside no `wklejam.db`, as a partial copy or
a deleted database leaves, is set aside on its own. Those images cannot be
brought back without the database that went with them.

wklejam never deletes a history it cannot read;
[ARCHITECTURE.md](../ARCHITECTURE.md#startup) says when and how it is set aside.

A Keychain item of the wrong length is never replaced, since it may be the right
item damaged or a different one; wklejam quits until it is fixed.

## Fix

To get the old history back, the Keychain item that encrypted it is needed:

1. Quit wklejam.
2. Restore the `Wklejam` item from a backup of the login keychain, replacing the
   one wklejam made (for example by restoring `login.keychain-db` from Time
   Machine; whether the item is in the backup is to verify).
3. In the data folder, move away the files of the new history: `wklejam.db`,
   `wklejam.db-wal`, `wklejam.db-shm` and `images/`.
4. Rename `wklejam.db.unreadable-<stamp>` to `wklejam.db`, each of its `-wal`
   and `-shm` files to `wklejam.db-wal` and `wklejam.db-shm`, and
   `images.unreadable-<stamp>` to `images`, all with the same stamp. If a crash
   left more than one stamp, use the latest one that has the `images` folder.
5. Open wklejam.

If the key is gone for good, or the history is from a build before encryption,
this build cannot read the old history. Once it is no longer wanted, delete the
`.unreadable-` files and folder, which also removes the plaintext of a history
from a build before encryption ([SECURITY.md](../../SECURITY.md#exposure) says
what deleting leaves behind).

For the wrong-length item, restore the right item as in step 2, or delete the
item in Keychain Access to start a new history; the old one is then set aside as
above.

## Verify

The panel shows the old cards and no notice, and images on image cards load.

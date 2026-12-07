# Payment Notifier : rappels de paiement automatiques (Windows)

Application console Go : à chaque ouverture de session Windows, elle lit la table `clients`
(PostgreSQL / Neon), envoie par email (SMTP) une facture PDF de rappel aux clients non payés,
met à jour `not1` / `not2` / `not3` à `fait` **uniquement après un envoi confirmé**, écrit ses logs, puis se termine.
Aucune table n'est créée ni modifiée (pas d'`AutoMigrate`).

## Règles de notification (fuseau `Africa/Algiers`, jours calendaires)

| Jours restants avant `dns_dt_exp` | Notification | Champ |
|---|---|---|
| 30 à 16 | 1re | `not1` |
| 15 à 8 | 2e | `not2` |
| 7 à 0 | 3e (dernier rappel) | `not3` |
| > 30 ou échéance dépassée | aucune | - |

Conditions : `paid = false`, `Mail1` valide, notification de la fenêtre courante différente de `fait`.
Seule la notification de la fenêtre courante est envoyée (un client à J-3 reçoit la 3e, pas la 1re ni la 2e).

**Anti-doublon** : `NotX` passe à `fait` seulement après la confirmation `250 OK` du serveur SMTP ; la mise à jour est
conditionnelle (`WHERE notX <> 'fait' AND paid = false`) ; un mutex Windows empêche deux instances simultanées.
Limite connue : si le PC s'éteint exactement entre l'envoi et la mise à jour en base, le rappel sera renvoyé au prochain démarrage.
Si la mise à jour échoue après l'envoi, une ligne `CRITIQUE` est écrite dans les logs.

## Installation

1. Installer [Go](https://go.dev/dl/) (>= 1.22) sur le PC de l'administrateur (ou compiler ailleurs et copier l'exe).
2. Double-cliquer `scripts\build.bat` : produit `payment-notifier.exe` (sans console) et `payment-notifier-console.exe` (avec logs à l'écran).
3. Copier `.env.example` en `.env` **à côté de l'exe** et le remplir (`DATABASE_URL`, `SMTP_*`, infos de la facture).
4. Tester sans rien envoyer (voir ci-dessous).
5. Double-cliquer `scripts\install.bat` : crée la tâche planifiée `PaymentNotifier` (à l'ouverture de session, +1 min de délai, sans fenêtre, une seule instance).
6. Test immédiat : `schtasks /Run /TN PaymentNotifier`, puis lire `logs\notifications.log`.

Désinstallation : `scripts\uninstall.bat`.

## Mode test

```
payment-notifier-console.exe --dry-run
```
Lit la base (lecture seule), génère les emails `.eml` et leurs PDF dans `dry-run\<date_heure>\`, **n'envoie rien et ne modifie pas la base**.
Les SMTP_* ne sont pas requis dans ce mode. Les `.eml` s'ouvrent dans Outlook / Thunderbird.

## Facture

PDF généré en Go, contenu piloté par `.env` (`COMPANY_*`, `INVOICE_*`). **Aucun montant n'est inventé** : la ligne « Montant »
n'apparaît que si `INVOICE_AMOUNT` est renseigné. La référence (`RAPPEL-<id>-N<niveau>-<date>`) n'est pas un numéro de facture comptable.
Le service affiché est le champ `plan` (à défaut : « Hébergement et nom de domaine »).

## Structure

`main.go` · `config/` · `database/` · `models/` · `services/` (règles + traitement) · `mailer/` (emails, PDF, SMTP) · `logger/` · `instance/` (verrou) · `scripts/`

## Logs et codes de sortie

`logs\notifications.log` (rotation à 5 Mo). Un log par client : IGNORÉ / ENVOI / OK / ÉCHEC / CRITIQUE. Les mots de passe ne sont jamais journalisés.
Codes : 0 ok · 2 configuration · 3 déjà lancé · 4 base inaccessible · 5 erreur de traitement · 6 au moins un envoi échoué.

## Notes

- `.env` contient des secrets : ne le partagez pas et ne le versionnez pas.
- SMTP : TLS obligatoire. Une connexion non chiffrée est refusée.
- Les dates sont lues comme `AAAA-MM-JJ` ; une date vide ou invalide ignore le client (journalisé).
- Tests : `go test ./...` (règles des 3 notifications, fuseau, génération email/PDF).

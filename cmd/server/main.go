package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"

	// Cache
	"quintaedizione.api/internal/cache"

	// OAuth2
	"quintaedizione.api/internal/oauth2"

	// Notifiche (email SMTP)
	"quintaedizione.api/internal/notifiche"

	// Utenti (utenti fisici: email+password)
	"quintaedizione.api/internal/utenti"
	utentipersistence "quintaedizione.api/internal/utenti/persistence"

	// APIKEY
	//"quintaedizione.api/internal/auth"

	"quintaedizione.api/internal/amministrazione"
	"quintaedizione.api/internal/archivio"
	archiviopersistence "quintaedizione.api/internal/archivio/persistence"
	archiviotransports "quintaedizione.api/internal/archivio/transports"
	"quintaedizione.api/internal/background"
	bgpersistence "quintaedizione.api/internal/background/persistence"
	bgtransports "quintaedizione.api/internal/background/transports"
	"quintaedizione.api/internal/classi"
	classipersistence "quintaedizione.api/internal/classi/persistence"
	classitransports "quintaedizione.api/internal/classi/transports"
	"quintaedizione.api/internal/condizioni"
	condizionipersistence "quintaedizione.api/internal/condizioni/persistence"
	condizionitransports "quintaedizione.api/internal/condizioni/transports"
	"quintaedizione.api/internal/contenuti"
	contenutipersistence "quintaedizione.api/internal/contenuti/persistence"
	contenutitransports "quintaedizione.api/internal/contenuti/transports"
	"quintaedizione.api/internal/deck"
	deckpersistence "quintaedizione.api/internal/deck/persistence"
	decktransports "quintaedizione.api/internal/deck/transports"
	"quintaedizione.api/internal/incantesimi"
	incantesimipersistence "quintaedizione.api/internal/incantesimi/persistence"
	incantesimitransports "quintaedizione.api/internal/incantesimi/transports"
	"quintaedizione.api/internal/incontri"
	incontripersistence "quintaedizione.api/internal/incontri/persistence"
	incontritransports "quintaedizione.api/internal/incontri/transports"
	"quintaedizione.api/internal/habitat"
	habitatpersistence "quintaedizione.api/internal/habitat/persistence"
	habitattransports "quintaedizione.api/internal/habitat/transports"
	"quintaedizione.api/internal/linguaggi"
	linguaggipersistence "quintaedizione.api/internal/linguaggi/persistence"
	linguaggitransports "quintaedizione.api/internal/linguaggi/transports"
	"quintaedizione.api/internal/maestrie"
	maestriepersistence "quintaedizione.api/internal/maestrie/persistence"
	maestrietransports "quintaedizione.api/internal/maestrie/transports"
	"quintaedizione.api/internal/mostri"
	mostripersistence "quintaedizione.api/internal/mostri/persistence"
	mostritransports "quintaedizione.api/internal/mostri/transports"
	"quintaedizione.api/internal/oggetti"
	"quintaedizione.api/internal/oggetti/persistence"
	"quintaedizione.api/internal/oggetti/transports"
	"quintaedizione.api/internal/personaggi"
	personaggitransports "quintaedizione.api/internal/personaggi/transports"
	"quintaedizione.api/internal/regole"
	regolepersistence "quintaedizione.api/internal/regole/persistence"
	regoletransports "quintaedizione.api/internal/regole/transports"
	"quintaedizione.api/internal/ricerca"
	ricercapersistence "quintaedizione.api/internal/ricerca/persistence"
	ricercatransports "quintaedizione.api/internal/ricerca/transports"
	"quintaedizione.api/internal/specie"
	speciepersistence "quintaedizione.api/internal/specie/persistence"
	specietransports "quintaedizione.api/internal/specie/transports"
	"quintaedizione.api/internal/talenti"
	talentipersistence "quintaedizione.api/internal/talenti/persistence"
	talentitransports "quintaedizione.api/internal/talenti/transports"

	"quintaedizione.api/internal/middleware"

	// ✅ Seeder — importati qui
	"quintaedizione.api/internal/seeder"
	"quintaedizione.api/internal/seeder/extractor"
	"quintaedizione.api/internal/seeder/parser"
	"quintaedizione.api/internal/seeder/pyseed"
	"quintaedizione.api/internal/seeder/state"
	"quintaedizione.api/internal/seeder/writer"
)

func main() {
	cfg := loadConfig()
	// senza JWT_SECRET i token sarebbero firmati con una chiave vuota
	if strings.TrimSpace(cfg.jwtSecret) == "" {
		log.Fatal("JWT_SECRET mancante: impostalo nel .env (una stringa lunga e casuale, vedi .env.example)")
	}

	// percorso relativo alla radice del progetto, come SEED_DIR (prima era un percorso assoluto di un'altra macchina, che
	// impediva l'avvio senza impostare la variabile d'ambiente).
	specPath := getEnv("OPENAPI_SPEC_PATH", filepath.Join("internal", "middleware", "Dnd_swagger_v1.yaml"))
	spec, specRouter, err := middleware.LoadOpenAPISpec(specPath)
	if err != nil {
		log.Fatalf("Errore nel caricamento della specifica OpenAPI: %v", err)
	}

	db, err := newDBConnection(cfg)
	if err != nil {
		log.Fatalf("impossibile connettersi al database: %v", err)
	}
	defer db.Close()

	log.Println("connessione al database stabilita")

	// ✅ Redis
	redisCache, err := cache.NewRedisCache(cfg.redisAddr, cfg.redisPassword, 0)
	if err != nil {
		// Redis non bloccante — l'app funziona anche senza cache
		log.Printf("WARN Redis non disponibile: %v — proseguo senza cache", err)
		redisCache = nil
	} else {
		log.Println("connessione Redis stabilita")
	}

	// ✅ OAuth2
	tokenManager := oauth2.NewTokenManager(cfg.jwtSecret, cache.TTLToken, cfg.jwtIssuer)
	clientStore := oauth2.NewPostgresClientStore(db)
	refreshStore := oauth2.NewPostgresRefreshTokenStore(db)
	oauth2Server := oauth2.NewServer(clientStore, tokenManager, refreshStore, cfg.oauth2RefreshTokenTTL)
	oauth2Mw := oauth2.NewMiddleware(tokenManager)
	quotaChecker := oauth2.NewQuotaChecker(db)
	rateLimitMw := oauth2.NewRateLimitMiddleware(quotaChecker)
	auditLogger := oauth2.NewAuditLogger(db)
	auditLogMw := oauth2.NewAuditLogMiddleware(auditLogger)

	// ✅ Utenti (utenti fisici: email+password)
	userStore := utentipersistence.NewPostgresUserStore(db)
	// grant password per i client di prima parte (lo Studio, fase 6)
	oauth2Server.ConUtenti(userStore, cfg.refreshTokenTTL)

	// ✅ Auto-seed PRIMA di tutto ciò che legge il DB all'avvio (bootstrap
	// admin, opzioni dei filtri del frontend, job in background): su un DB
	// vuoto crea lo schema e carica il seed in modo sincrono. Prima girava in
	// una goroutine dopo questi passi, che fallivano ("la relazione utenti non
	// esiste") e richiedevano un riavvio. Resta asincrono solo il fallback
	// sulla pipeline Go+Claude, che può durare a lungo.
	if cfg.autoSeed {
		if err := runAutoSeed(db, cfg); err != nil {
			log.Printf("WARN autoSeed: %v", err)
			// Non blocca lo startup
		}
	}

	// ✅ Bootstrap admin — solo se configurato via env e nessun admin esiste
	// ancora (idempotente, non sovrascrive un admin già presente).
	if cfg.adminBootstrapEmail != "" && cfg.adminBootstrapPassword != "" {
		if err := userStore.BootstrapAdmin(context.Background(), cfg.adminBootstrapEmail, cfg.adminBootstrapPassword, "Admin"); err != nil {
			log.Printf("WARN BootstrapAdmin: %v", err)
		} else {
			log.Printf("bootstrap admin verificato (%s)", cfg.adminBootstrapEmail)
		}
	}

	// ✅ Notifiche (email SMTP — se SMTP_HOST non è impostato, il mailer resta
	// nil: gli inviti falliscono silenziosamente in log, la registrazione
	// funziona comunque)
	var mailer notifiche.Mailer
	if cfg.smtpHost != "" {
		mailer = notifiche.NewSMTPMailer(cfg.smtpHost, cfg.smtpPort, cfg.smtpUser, cfg.smtpPassword, cfg.smtpFrom)
	} else {
		log.Println("WARN SMTP_HOST non impostato — le email di notifica non verranno inviate")
	}

	// accesso e amministrazione in REST (fase 6 dello Studio): /rest/io,
	// /rest/registrazioni, /rest/admin/... (scope admin), più la richiesta
	// pubblica POST /auth/registrati. La webui /app e il login con le sessioni
	// della webui sono stati tolti con la fase 7 (docs/riferimento).
	amministrazioneHandler := amministrazione.NewHandler(userStore, clientStore, auditLogger, mailer, cfg.adminNotifyEmail, db,
		os.Getenv("STUDIO_URL"))

	// ✅ Job in background: retention log per-chiamata (1 mese) + promemoria
	// scadenza password utenti fisici (7 giorni prima) — girano insieme,
	// una volta all'avvio e poi ogni 24h.
	startBackgroundJobs(auditLogger, userStore, mailer)

	// Wiring API KEY
	//authRepo       := auth.NewRepository(db)
	//authMiddleware := auth.NewMiddleware(authRepo)

	// Wiring oggetti
	repo := persistence.NewPostgresRepository(db)
	svc := oggetti.NewService(repo)
	objhandler := transports.NewOggettiHTTPHandler(svc)

	// Wiring background
	bgRepo := bgpersistence.NewPostgresRepository(db)
	bgSvc := background.NewService(bgRepo)
	bgHandler := bgtransports.NewBackgroundHTTPHandler(bgSvc)

	// Wiring maestrie
	maestrieRepo := maestriepersistence.NewPostgresRepository(db)
	maestrieSvc := maestrie.NewService(maestrieRepo)
	maestrieHandler := maestrietransports.NewMaestrieHTTPHandler(maestrieSvc)

	// Wiring linguaggi
	linguaggiRepo := linguaggipersistence.NewPostgresRepository(db)
	linguaggiSvc := linguaggi.NewService(linguaggiRepo)
	linguaggiHandler := linguaggitransports.NewLinguaggiHTTPHandler(linguaggiSvc)

	// Wiring habitat dei mostri (catalogo dal Manuale dei mostri 2024; quelli
	// degli utenti sono contenuti di tipo habitat)
	habitatSvc := habitat.NewService(habitatpersistence.NewPostgresRepository(db))
	habitatHandler := habitattransports.NewHTTPHandler(habitatSvc)

	// Wiring condizioni
	condizioniRepo := condizionipersistence.NewPostgresRepository(db)
	condizioniSvc := condizioni.NewService(condizioniRepo)
	condizioniHandler := condizionitransports.NewCondizioniHTTPHandler(condizioniSvc)

	// Wiring talenti
	talentiRepo := talentipersistence.NewPostgresRepository(db)
	talentiSvc := talenti.NewService(talentiRepo)
	talentiHandler := talentitransports.NewTalentiHTTPHandler(talentiSvc)

	// Wiring specie
	specieRepo := speciepersistence.NewPostgresRepository(db)
	specieSvc := specie.NewService(specieRepo)
	specieHandler := specietransports.NewSpecieHTTPHandler(specieSvc)

	// Wiring regole
	regoleRepo := regolepersistence.NewPostgresRepository(db)
	regoleSvc := regole.NewService(regoleRepo)
	regoleHandler := regoletransports.NewRegoleHTTPHandler(regoleSvc)

	// Wiring mostri
	mostriRepo := mostripersistence.NewPostgresRepository(db)
	mostriSvc := mostri.NewService(mostriRepo)
	mostriHandler := mostritransports.NewMostriHTTPHandler(mostriSvc)
	// statistiche del catalogo per GS e stima del GS (riferimenti dal catalogo)
	analisiHandler := mostritransports.NewAnalisiHTTPHandler(mostri.NewAnalisi(mostriRepo))

	// Wiring incantesimi
	incantesimiRepo := incantesimipersistence.NewPostgresRepository(db)
	incantesimiSvc := incantesimi.NewService(incantesimiRepo)
	incantesimiHandler := incantesimitransports.NewIncantesimiHTTPHandler(incantesimiSvc)

	// Wiring classi
	classiRepo := classipersistence.NewPostgresRepository(db)
	classiSvc := classi.NewService(classiRepo)
	classiHandler := classitransports.NewClassiHTTPHandler(classiSvc)

	// Wiring ricerca
	ricercaRepo := ricercapersistence.NewPostgresRepository(db)
	ricercaSvc := ricerca.NewService(ricercaRepo)
	ricercaHandler := ricercatransports.NewRicercaHTTPHandler(ricercaSvc)

	// Wiring incontri (budget di PE e calcolo della difficoltà)
	incontriRepo := incontripersistence.NewPostgresRepository(db)
	incontriSvc := incontri.NewService(incontriRepo)
	incontriHandler := incontritransports.NewIncontriHTTPHandler(incontriSvc)

	// Wiring contenuti creati dagli utenti: la forma dei dati di ogni tipo è
	// quella del suo schema nello swagger
	contenutiRegistro := contenuti.NewRegistro(spec)
	contenutiRegistro.Registra("incontro", contenuti.TipoRegistrato{
		Schema:    "IncontroSalvato",
		Semantica: incontri.ValidaIncontroSalvato(incontriSvc),
	})
	contenutiRepo := contenutipersistence.NewPostgresRepository(db)
	contenutiSvc := contenuti.NewService(contenutiRepo, contenutiRegistro)

	// Wiring mazzi di incantesimi: incantesimi disponibili per classe e
	// livello, PDF delle carte; incantesimi e mazzi degli utenti sono due
	// tipi di contenuto dell'archivio
	deckRepo := deckpersistence.NewPostgresRepository(db)
	deckSvc := deck.NewService(deckRepo, incantesimiSvc, contenutiSvc)
	deckHandler := decktransports.NewDeckHTTPHandler(deckSvc)
	// contenutoVisibile: l'id è di un contenuto di quel tipo che chi chiama
	// (indicato dal contesto) può vedere
	contenutoVisibile := func(ctx context.Context, id, tipo string) (bool, error) {
		chi, _ := contenuti.ChiamanteDa(ctx)
		c, err := contenutiSvc.Leggi(ctx, chi, id)
		if errors.Is(err, contenuti.ErrNonTrovato) {
			return false, nil
		}
		return err == nil && c.Tipo == tipo, err
	}
	contenutiRegistro.Registra(deck.TipoIncantesimo, contenuti.TipoRegistrato{
		Schema: "DatiIncantesimo",
		// `classi` può indicare anche una classe di un utente
		Semantica: deck.ValidaIncantesimoUtente(deckRepo, func(ctx context.Context, id string) (bool, error) {
			return contenutoVisibile(ctx, id, classi.TipoContenutoClasse)
		}),
	})
	contenutiRegistro.Registra(habitat.TipoContenuto, contenuti.TipoRegistrato{
		Schema:    "DatiHabitat",
		Semantica: habitat.ValidaHabitatUtente(),
	})
	contenutiRegistro.Registra(mostri.TipoContenuto, contenuti.TipoRegistrato{
		Schema: "DatiMostro",
		// gli habitat: del catalogo o di un utente, visibili a chi salva
		Semantica: mostri.ValidaMostroUtente(func(ctx context.Context, id string) (bool, error) {
			if ok, err := habitatSvc.Esiste(ctx, id); ok || err != nil {
				return ok, err
			}
			return contenutoVisibile(ctx, id, habitat.TipoContenuto)
		}),
		Normalizza: mostri.AssegnaIdentificativi(),
	})
	// i mostri degli utenti si mettono a budget negli incontri come quelli del catalogo
	incontri.CollegaMostriUtente(incontriSvc, incontri.NuoviMostriUtente(contenutiSvc))
	contenutiRegistro.Registra(oggetti.TipoContenuto, contenuti.TipoRegistrato{
		Schema:    "DatiOggetto",
		Semantica: oggetti.ValidaOggettoUtente(),
	})
	// le sottoclassi degli utenti: di una classe del catalogo o di una classe
	// creata da un utente, che chi salva deve poter vedere
	riferimentiClassi := classi.Riferimenti{
		ClasseCatalogo: func(ctx context.Context, id string) (bool, error) {
			nomi, err := deckRepo.NomiClassi(ctx)
			_, ok := nomi[id]
			return ok, err
		},
		IncantesimiCatalogo: func(ctx context.Context, ids []string) (map[string]bool, error) {
			voci, err := deckRepo.IncantesimiPerID(ctx, ids)
			trovati := make(map[string]bool, len(voci))
			for _, v := range voci {
				trovati[v.ID] = true
			}
			return trovati, err
		},
		ContenutoVisibile: contenutoVisibile,
	}
	contenutiRegistro.Registra(classi.TipoContenutoSottoclasse, contenuti.TipoRegistrato{
		Schema:     "DatiSottoClasse",
		Semantica:  classi.ValidaSottoclasseUtente(riferimentiClassi),
		Normalizza: classi.AssegnaIdentificativiSottoclasse(),
	})
	contenutiRegistro.Registra(classi.TipoContenutoClasse, contenuti.TipoRegistrato{
		Schema:     "DatiClasse",
		Semantica:  classi.ValidaClasseUtente(riferimentiClassi),
		Normalizza: classi.AssegnaIdentificativiClasse(),
	})
	// specie, talenti e background degli utenti (richiesta del 30/11/2026):
	// si scelgono nei personaggi come quelli del catalogo
	contenutiRegistro.Registra(specie.TipoContenuto, contenuti.TipoRegistrato{
		Schema:     "DatiSpecie",
		Semantica:  specie.ValidaSpecieUtente(),
		Normalizza: specie.AssegnaIdentificativiSpecie(),
	})
	contenutiRegistro.Registra(talenti.TipoContenuto, contenuti.TipoRegistrato{
		Schema:     "DatiTalento",
		Semantica:  talenti.ValidaTalentoUtente(),
		Normalizza: talenti.AssegnaIdentificativiTalento(),
	})
	// trovato: una lettura del catalogo che dice «non trovato» vale false
	trovato := func(err error) (bool, error) {
		if err == nil {
			return true, nil
		}
		t := strings.ToLower(err.Error())
		if strings.Contains(t, "non trovat") || strings.Contains(t, "not found") || strings.Contains(t, "nessun oggetto trovato") {
			return false, nil
		}
		return false, err
	}
	contenutiRegistro.Registra(background.TipoContenuto, contenuti.TipoRegistrato{
		Schema: "DatiBackground",
		// talento, strumenti e oggetti: del catalogo o di un utente, visibili a chi salva
		Semantica: background.ValidaBackgroundUtente(background.Riferimenti{
			TalentoCatalogo: func(ctx context.Context, id string) (bool, error) {
				t, err := talentiSvc.GetByID(ctx, id)
				if err == nil && t == nil {
					return false, nil
				}
				return trovato(err)
			},
			OggettoCatalogo: func(ctx context.Context, id string) (bool, error) {
				o, err := svc.GetOggettoByID(ctx, id)
				if err == nil && o == nil {
					return false, nil
				}
				return trovato(err)
			},
			ContenutoVisibile: contenutoVisibile,
		}),
	})
	// Wiring personaggi: la scheda si calcola dalle voci del catalogo, lette
	// dai service dei domini nella forma dell'API
	// Classi, sottoclassi e incantesimi possono essere contenuti di utenti
	// (id "cu-..."): si leggono dall'archivio, se chi chiama può vederli, e
	// hanno le stesse chiavi delle voci del catalogo
	contenutoPerScheda := func(ctx context.Context, id, tipo string) (interface{}, error) {
		chi, _ := contenuti.ChiamanteDa(ctx)
		c, err := contenutiSvc.Leggi(ctx, chi, id)
		if errors.Is(err, contenuti.ErrNonTrovato) || (err == nil && c.Tipo != tipo) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		var doc map[string]interface{}
		if err := json.Unmarshal(c.Dati, &doc); err != nil {
			return nil, err
		}
		doc["id"] = c.ID
		return doc, nil
	}
	daUtente := func(id string) bool { return strings.HasPrefix(id, "cu-") }
	personaggiSvc := personaggi.NewService(personaggi.CatalogoDaServizi{
		personaggi.GenereClasse: func(ctx context.Context, id string) (interface{}, error) {
			if daUtente(id) {
				return contenutoPerScheda(ctx, id, classi.TipoContenutoClasse)
			}
			return classiSvc.GetByID(ctx, id)
		},
		personaggi.GenereSottoclasse: func(ctx context.Context, id string) (interface{}, error) {
			if daUtente(id) {
				return contenutoPerScheda(ctx, id, classi.TipoContenutoSottoclasse)
			}
			return classiSvc.GetSottoclassiByID(ctx, id)
		},
		// specie, background, talenti e oggetti possono essere contenuti di utenti
		personaggi.GenereSpecie: func(ctx context.Context, id string) (interface{}, error) {
			if daUtente(id) {
				return contenutoPerScheda(ctx, id, specie.TipoContenuto)
			}
			return specieSvc.GetByID(ctx, id)
		},
		personaggi.GenereBackground: func(ctx context.Context, id string) (interface{}, error) {
			if daUtente(id) {
				return contenutoPerScheda(ctx, id, background.TipoContenuto)
			}
			return bgSvc.GetByID(ctx, id)
		},
		personaggi.GenereTalento: func(ctx context.Context, id string) (interface{}, error) {
			if daUtente(id) {
				return contenutoPerScheda(ctx, id, talenti.TipoContenuto)
			}
			return talentiSvc.GetByID(ctx, id)
		},
		personaggi.GenereOggetto: func(ctx context.Context, id string) (interface{}, error) {
			if daUtente(id) {
				return contenutoPerScheda(ctx, id, oggetti.TipoContenuto)
			}
			return svc.GetOggettoByID(ctx, id)
		},
		personaggi.GenereIncantesimo: func(ctx context.Context, id string) (interface{}, error) {
			if daUtente(id) {
				return contenutoPerScheda(ctx, id, deck.TipoIncantesimo)
			}
			return incantesimiSvc.GetByID(ctx, id)
		},
		personaggi.GenereRegola: func(ctx context.Context, id string) (interface{}, error) { return regoleSvc.GetByID(ctx, id) },
		// le maestrie delle armi: nome e descrizione nell'attacco della scheda
		personaggi.GenereMaestria: func(ctx context.Context, id string) (interface{}, error) { return maestrieSvc.GetByID(ctx, id) },
	})
	personaggiHandler := personaggitransports.NewPersonaggiHTTPHandler(personaggiSvc)
	contenutiRegistro.Registra(personaggi.TipoContenuto, contenuti.TipoRegistrato{
		Schema:    "Personaggio",
		Semantica: personaggi.ValidaPersonaggio(personaggiSvc),
	})
	contenutiRegistro.Registra(deck.TipoDeck, contenuti.TipoRegistrato{
		Schema:    "Deck",
		Semantica: deck.ValidaDeck(deckSvc, deckRepo, contenutiRepo.Trova),
	})
	contenutiHandler := contenutitransports.NewContenutiHTTPHandler(contenutiSvc)
	// archivio delle applicazioni (lo Studio): documenti e immagini di chi chiama
	archivioHandler := archiviotransports.NewArchivioHTTPHandler(archivio.NewService(archiviopersistence.NewPostgresRepository(db)))

	// Router
	router := mux.NewRouter()

	// ✅ Endpoint OAuth2 — PUBBLICO (nessuna auth)
	router.HandleFunc("/oauth2/token", oauth2Server.HandleToken).Methods(http.MethodPost)

	// ✅ Richiesta di registrazione pubblica (POST /auth/registrati): utenze
	// tecniche per chi integra un'applicazione; gli utenti dello Studio si
	// registrano dallo Studio (/rest/registrazioni)
	amministrazioneHandler.RegistraPubbliche(router)

	// Health check (pubblico, senza autenticazione)
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods(http.MethodGet)

	// Contratto dell'API (esito 79): la specifica OpenAPI, pubblica, per le
	// applicazioni che si integrano, con l'ordine delle proprietà (x-ordine)
	contratto, err := middleware.Contratto(spec, middleware.OrdineProprieta(specPath))
	if err != nil {
		log.Fatalf("contratto: %v", err)
	}
	router.HandleFunc("/openapi.json", contratto).Methods(http.MethodGet)

	// Subrouter /rest protetto dal middleware
	api := router.PathPrefix("/rest").Subrouter()
	api.Use(oauth2Mw.Authenticate) // ← applica autenticazione OAUTH2 a tutti gli endpoint /rest
	//api.Use(authMiddleware.Authenticate) // ← applica autenticazione APIKEY a tutti gli endpoint /rest
	api.Use(rateLimitMw.Limit) // ← tetto giornaliero di chiamate per client (dopo Authenticate, prima della validazione swagger)
	api.Use(middleware.SwaggerCompliance(spec, specRouter))
	api.Use(auditLogMw.Log) // ← log per-chiamata (chi, quando, endpoint, esito), consultabile da /rest/admin/registro

	// ✅ Applica cache middleware per le GET
	if redisCache != nil {
		// /rest/contenuti dipende da chi chiama: mai dalla cache
		// la cache vale solo per le letture del catalogo SRD, uguali per tutti:
	// ciò che dipende da chi chiama (/rest/contenuti, /rest/incontri/mostri
	// con i mostri degli utenti) e ogni endpoint nuovo non in elenco restano
	// fuori (esito 33)
	api.Use(cache.NewHTTPCacheMiddleware(redisCache, "rest", cache.TTLDefault).SoloPercorsi(
		"/rest/background", "/rest/classi", "/rest/condizioni", "/rest/incantesimi", "/rest/linguaggi",
		"/rest/maestrie", "/rest/mostri", "/rest/oggetti", "/rest/regole", "/rest/specie", "/rest/talenti",
		"/rest/ricerca/suggerimenti", "/rest/incontri/budget-pe",
	).Middleware)
	}

	objhandler.RegisterRoutes(api)
	bgHandler.RegisterRoutes(api)
	maestrieHandler.RegisterRoutes(api)
	linguaggiHandler.RegisterRoutes(api)
	habitatHandler.RegisterRoutes(api)
	condizioniHandler.RegisterRoutes(api)
	talentiHandler.RegisterRoutes(api)
	specieHandler.RegisterRoutes(api)
	regoleHandler.RegisterRoutes(api)
	// prima di /mostri/{id-mostro}, che prenderebbe «statistiche» per un id
	analisiHandler.RegisterRoutes(api)
	mostriHandler.RegisterRoutes(api)
	incantesimiHandler.RegisterRoutes(api)
	classiHandler.RegisterRoutes(api)
	ricercaHandler.RegisterRoutes(api)
	incontriHandler.RegisterRoutes(api)
	personaggiHandler.RegisterRoutes(api)
	contenutiHandler.RegisterRoutes(api)
	archivioHandler.RegisterRoutes(api)
	deckHandler.RegisterRoutes(api)
	// accesso e amministrazione in REST (fase 6 dello Studio)
	amministrazioneHandler.RegisterRoutes(api)

	addr := fmt.Sprintf(":%s", cfg.serverPort)
	log.Printf("server in ascolto su http://localhost%s", addr)
	log.Printf("  POST http://localhost%s/oauth2/token (pubblico, grant client_credentials/refresh_token; password per i client di prima parte)", addr)
	log.Printf("  POST http://localhost%s/auth/registrati (pubblico, tipo client o utente)", addr)
	log.Printf("  GET  http://localhost%s/health (pubblico)", addr)
	log.Printf("  GET  http://localhost%s/openapi.json (pubblico, il contratto dell'API)", addr)
	log.Printf("  GET  http://localhost%s/rest/io, POST /rest/registrazioni, /rest/admin/... (accesso e amministrazione)", addr)
	log.Printf("  GET  http://localhost%s/rest/oggetti", addr)
	log.Printf("  GET  http://localhost%s/rest/oggetti/{id-oggetto}", addr)
	log.Printf("  GET  http://localhost%s/rest/background", addr)
	log.Printf("  GET  http://localhost%s/rest/background/{id-background}", addr)
	log.Printf("  GET  http://localhost%s/rest/maestrie", addr)
	log.Printf("  GET  http://localhost%s/rest/maestrie/{id-maestria}", addr)
	log.Printf("  GET  http://localhost%s/rest/linguaggi", addr)
	log.Printf("  GET  http://localhost%s/rest/linguaggi/{id-linguaggio}", addr)
	log.Printf("  GET  http://localhost%s/rest/habitat (anche /{id-habitat}: habitat dei mostri)", addr)
	log.Printf("  GET  http://localhost%s/rest/condizioni", addr)
	log.Printf("  GET  http://localhost%s/rest/condizioni/{id-condizione}", addr)
	log.Printf("  GET  http://localhost%s/rest/talenti", addr)
	log.Printf("  GET  http://localhost%s/rest/talenti/{id-talento}", addr)
	log.Printf("  GET  http://localhost%s/rest/specie", addr)
	log.Printf("  GET  http://localhost%s/rest/specie/{id-specie}", addr)
	log.Printf("  GET  http://localhost%s/rest/regole", addr)
	log.Printf("  GET  http://localhost%s/rest/regole/{id-regola}", addr)
	log.Printf("  GET  http://localhost%s/rest/mostri", addr)
	log.Printf("  GET  http://localhost%s/rest/mostri/{id-mostro}", addr)
	log.Printf("  GET  http://localhost%s/rest/mostri/statistiche (mediane e intervalli del catalogo per GS e tipo)", addr)
	log.Printf("  POST http://localhost%s/rest/mostri/stima-gs (GS stimato di un mostro, con i passaggi)", addr)
	log.Printf("  GET  http://localhost%s/rest/incantesimi", addr)
	log.Printf("  GET  http://localhost%s/rest/incantesimi/{id-incantesimo}", addr)
	log.Printf("  GET  http://localhost%s/rest/classi", addr)
	log.Printf("  GET  http://localhost%s/rest/classi/{id-classe}", addr)
	log.Printf("  GET  http://localhost%s/rest/classi/{id-classe}/sotto-classi", addr)
	log.Printf("  GET  http://localhost%s/rest/classi/{id-classe}/sotto-classi/{id-sotto-classe}", addr)
	log.Printf("  POST  http://localhost%s/rest/ricerca", addr)
	log.Printf("  GET  http://localhost%s/rest/ricerca/suggerimenti?q=... (ricerca per nome su tutti i domini)", addr)
	log.Printf("  GET  http://localhost%s/rest/incontri/budget-pe", addr)
	log.Printf("  GET  http://localhost%s/rest/incontri/mostri (elenco leggero dei mostri, con filtro sui PE)", addr)
	log.Printf("  POST  http://localhost%s/rest/incontri/calcolo (budget di PE di un gruppo e difficoltà dei mostri scelti)", addr)
	log.Printf("  POST  http://localhost%s/rest/incantesimi/disponibili (incantesimi che un personaggio può scegliere, per classi e livelli)", addr)
	log.Printf("  POST  http://localhost%s/rest/incantesimi/carte (PDF delle carte degli incantesimi)", addr)
	log.Printf("  GET/POST  http://localhost%s/rest/contenuti (contenuti creati dagli utenti; anche /{id}, /{id}/richiesta-pubblicazione, /{id}/decisione)", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("errore avvio server: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Job in background: retention log per-chiamata + promemoria scadenza
// password utenti fisici
// ---------------------------------------------------------------------------

const (
	auditLogRetention       = 30 * 24 * time.Hour // 1 mese, vedi internal/oauth2.AuditLogger.Purge
	promemoriaPasswordEntro = 7 * 24 * time.Hour  // preavviso rinnovo password 7 giorni prima della scadenza
)

// startBackgroundJobs avvia un ticker giornaliero (più un'esecuzione subito
// all'avvio) che applica la retention del log per-chiamata e invia i
// promemoria di scadenza password — nessuna infrastruttura di scheduling
// esterna in questo progetto, stesso spirito della goroutine già usata per
// l'auto-seed.
func startBackgroundJobs(auditLogger *oauth2.AuditLogger, userStore utenti.UserStore, mailer notifiche.Mailer) {
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if n, err := auditLogger.Purge(ctx, time.Now().UTC().Add(-auditLogRetention)); err != nil {
			log.Printf("WARN purge chiamate_log: %v", err)
		} else if n > 0 {
			log.Printf("purge chiamate_log: %d righe eliminate (retention 1 mese)", n)
		}

		utentiInScadenza, err := userStore.ListInScadenzaPassword(ctx, promemoriaPasswordEntro)
		if err != nil {
			log.Printf("WARN ListInScadenzaPassword: %v", err)
			return
		}
		for _, u := range utentiInScadenza {
			if mailer != nil {
				notifiche.InviaAsync(mailer, u.Email, "La tua password sta per scadere",
					fmt.Sprintf("Ciao %s,\n\nla tua password scadrà il %s. Accedi allo Studio e usa \"Password\", in alto a destra, per rinnovarla prima della scadenza.",
						u.Nome, u.PasswordScadeIl.Format("02/01/2006")))
			}
			if err := userStore.MarcaPromemoriaInviato(context.Background(), u.ID); err != nil {
				log.Printf("WARN MarcaPromemoriaInviato per %s: %v", u.ID, err)
			}
		}
	}

	go func() {
		run()
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			run()
		}
	}()
}

// ---------------------------------------------------------------------------
// Configurazione
// ---------------------------------------------------------------------------

type config struct {
	dbHost     string
	dbPort     string
	dbUser     string
	dbPassword string
	dbName     string
	dbSSLMode  string
	serverPort string

	// Redis
	redisAddr     string
	redisPassword string
	// JWT / OAuth2
	jwtSecret string
	jwtIssuer string

	// Refresh token degli utenti (grant password dei client di prima parte,
	// lo Studio): più lungo perché sostiene una sessione, rinnovata dal server
	// dello Studio; non è esposto al browser.
	refreshTokenTTL time.Duration

	// Refresh token OAuth2 M2M diretto (grant refresh_token su
	// /oauth2/token) — deliberatamente breve: un client M2M possiede già il
	// client_secret a lungo termine, quindi un refresh token di vita breve
	// riduce il danno potenziale in caso di furto senza costringere a
	// nient'altro che a ripresentare client_id/secret più spesso.
	oauth2RefreshTokenTTL time.Duration

	// SMTP (notifiche email)
	smtpHost         string
	smtpPort         string
	smtpUser         string
	smtpPassword     string
	smtpFrom         string
	adminNotifyEmail string

	// Bootstrap admin — se entrambe impostate e nessun admin esiste ancora,
	// il server ne crea uno automaticamente all'avvio (idempotente, mai un
	// secondo admin). Lasciate vuote su un deploy dove l'admin è già stato
	// creato a mano (nessun impatto: BootstrapAdmin non fa nulla se un
	// admin esiste già).
	adminBootstrapEmail    string
	adminBootstrapPassword string

	autoSeed     bool
	seedPDFPath  string
	anthropicKey string

	// Seeder v2 (Python)
	seedDir           string
	seedScriptsDir    string
	seedSourcePDFPath string
	seedSchemaFile    string
	pythonExecutable  string
}

func loadConfig() config {
	seedPath := getEnv("SEED_PDF_PATH", "")
	return config{
		dbHost:     getEnv("DB_HOST", "localhost"),
		dbPort:     getEnv("DB_PORT", "5433"),
		dbUser:     getEnv("DB_USER", "postgres"),
		// nessun valore predefinito per i segreti: vengono solo dal .env
		dbPassword: getEnv("DB_PASSWORD", ""),
		dbName:     getEnv("DB_NAME", "quintaedizione"),
		dbSSLMode:  getEnv("DB_SSLMODE", "disable"),
		serverPort: getEnv("SERVER_PORT", "8083"),

		redisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		redisPassword: getEnv("REDIS_PASSWORD", ""),
		jwtSecret:     getEnv("JWT_SECRET", ""),
		jwtIssuer:     getEnv("JWT_ISSUER", "quintaedizione.api"),

		refreshTokenTTL: getEnvDuration("REFRESH_TOKEN_TTL", 30*24*time.Hour),

		oauth2RefreshTokenTTL: getEnvDuration("OAUTH2_REFRESH_TOKEN_TTL", 1*time.Hour),

		smtpHost:         getEnv("SMTP_HOST", ""),
		smtpPort:         getEnv("SMTP_PORT", "587"),
		smtpUser:         getEnv("SMTP_USER", ""),
		smtpPassword:     getEnv("SMTP_PASSWORD", ""),
		smtpFrom:         getEnv("SMTP_FROM", "no-reply@quintaedizione.api"),
		adminNotifyEmail: getEnv("ADMIN_NOTIFY_EMAIL", ""),

		adminBootstrapEmail:    getEnv("ADMIN_BOOTSTRAP_EMAIL", ""),
		adminBootstrapPassword: getEnv("ADMIN_BOOTSTRAP_PASSWORD", ""),

		autoSeed:     seedPath != "",
		seedPDFPath:  seedPath,
		anthropicKey: getEnv("ANTHROPIC_API_KEY", ""),

		seedDir:           getEnv("SEED_DIR", "db/seed"),
		seedScriptsDir:    getEnv("SEED_SCRIPTS_DIR", "assets/srd"),
		seedSourcePDFPath: getEnv("SEED_SOURCE_PDF_PATH", "assets/srd/srd-5e-2024-IT.pdf"),
		seedSchemaFile:    getEnv("SEED_SCHEMA_FILE", "db/migrations/srd_tables_migration"),
		pythonExecutable:  getEnv("PYTHON_EXECUTABLE", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		return defaultValue
	}
	return d
}

func getEnvBool(key string, defaultValue bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		return defaultValue
	}
	return b
}

// ---------------------------------------------------------------------------
// Connessione DB
// ---------------------------------------------------------------------------

func newDBConnection(cfg config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.dbHost,
		cfg.dbPort,
		cfg.dbUser,
		cfg.dbPassword,
		cfg.dbName,
		cfg.dbSSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}

	// Verifica connessione
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("db.Ping: %w", err)
	}

	// Pool settings
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	return db, nil
}

// isDatabaseSeeded verifica alcune tabelle chiave di domini diversi (non
// solo 'incantesimi'): il DB è considerato popolato solo se tutte hanno
// almeno una riga. Se una tabella non esiste ancora (schema non creato) o
// la query fallisce, il DB è considerato non popolato.
func isDatabaseSeeded(db *sql.DB) bool {
	tabelle := []string{"incantesimi", "classi", "mostri", "oggetti", "background"}
	for _, t := range tabelle {
		var count int
		if err := db.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM %s`, t)).Scan(&count); err != nil {
			return false
		}
		if count == 0 {
			return false
		}
	}
	return true
}

func runAutoSeed(db *sql.DB, cfg config) error {
	// Controlla se il DB è già popolato: verifica alcune tabelle chiave di
	// domini diversi, non solo 'incantesimi', per rilevare anche un seeding
	// parziale/interrotto (es. incantesimi popolata ma classi vuota).
	if isDatabaseSeeded(db) {
		log.Println("DB già popolato — skip autoSeed")
		return nil
	}

	log.Println("DB vuoto — avvio autoSeed (pyseed, fallback su pipeline Go+Claude)")

	// pyseed in modo sincrono: con seed_completo.sql presente dura circa un
	// secondo (senza, rigenera il seed dal PDF: un paio di minuti, comunque
	// necessari prima che l'API abbia dati da servire). Solo il fallback LLM
	// gira in background.
	ctx := context.Background()
	{
		orch := pyseed.NewOrchestrator(pyseed.Config{
			SchemaMigrationFile:  cfg.seedSchemaFile,
			SchemaChecker:        pyseed.NewPostgresSchemaChecker(db, "incantesimi"),
			PrimarySeedFile:      filepath.Join(cfg.seedDir, "primary", "seed_completo.sql"),
			ScriptsDir:           cfg.seedScriptsDir,
			PreprocessorScript:   "srd_preprocessor.py",
			MapperScript:         "srd_to_db.py",
			SourcePDFPath:        cfg.seedSourcePDFPath,
			IntermediateJSONPath: filepath.Join(cfg.seedDir, ".generated", "output_completo.json"),
			OutputDir:            filepath.Join(cfg.seedDir, "primary"),
			PythonCandidates:     pythonCandidates(cfg.pythonExecutable),
			Runner:               pyseed.NewOSExecRunner(),
			Loader:               pyseed.NewPostgresSQLLoader(db),
		})

		if err := orch.Run(ctx); err != nil {
			log.Printf("WARN pyseed fallito, fallback su pipeline Go+Claude in background: %v", err)
			go runLegacyLLMSeed(ctx, db, cfg)
			return nil
		}
		log.Println("pyseed completato con successo")
	}

	return nil
}

// runLegacyLLMSeed è la pipeline di seeding Go+Claude preesistente, usata
// come fallback quando il flusso pyseed (schema+seed via Python/SQL) fallisce.
func runLegacyLLMSeed(ctx context.Context, db *sql.DB, cfg config) {
	if cfg.seedPDFPath == "" {
		log.Println("SEED_PDF_PATH non impostato — skip fallback LLM")
		return
	}

	log.Printf("avvio fallback LLM da %s", cfg.seedPDFPath)

	ext := extractor.NewPDFExtractor()
	par := parser.NewAnthropicParser(cfg.anthropicKey)
	stateM := state.NewPostgresStateManager(db)
	wri := writer.NewPostgresWriter(db)

	pipeline := seeder.NewPipeline(seeder.PipelineConfig{
		PDFPath:      cfg.seedPDFPath,
		Tipi:         []string{"oggetti", "incantesimi", "mostri", "specie", "classi", "background", "talenti", "condizioni", "maestrie", "regole"},
		DryRun:       false,
		Reset:        false,
		Extractor:    ext,
		Parser:       par,
		StateManager: stateM,
		Writer:       wri,
	})

	if err := pipeline.Run(ctx); err != nil {
		log.Printf("autoSeed (fallback LLM) errore: %v", err)
	}
}

// pythonCandidates costruisce l'ordine di ricerca dell'eseguibile python:
// override esplicito (se impostato), poi "python", poi "python3".
func pythonCandidates(override string) []string {
	if override != "" {
		return []string{override, "python", "python3"}
	}
	return []string{"python", "python3"}
}

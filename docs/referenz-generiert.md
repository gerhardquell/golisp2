# GoLisp2 — Generierte Funktionsreferenz

> Automatisch erzeugt aus `(env-symbols)`. Vollständigkeit ist strukturell garantiert. Die Beschreibungstexte werden in `tools/gen-reference.lisp` gepflegt (*ref-docs*) — NICHT in dieser Datei, sie wird bei jedem Lauf komplett überschrieben. Neue Symbole ohne *ref-docs*-Eintrag erscheinen mit leerer Beschreibungsspalte.
> Neu generieren: `./build/golisp2 tools/gen-reference.lisp`

| Symbol | Beschreibung |
|---|---|
| `%bad-spec` | Intern: Fehler bei ungueltiger typep-Spec (types.lisp) |
| `%builtin-subtype?` | Intern: Subtyp-Pruefung in *type-parents* (types.lisp) |
| `%builtin-type?` | Intern: Pruefung ob Name ein eingebauter Typ ist (types.lisp) |
| `%cell-type` | Intern: Kern-Typ einer Cell als Symbol (celltype.go) |
| `%check-special` | Intern: special-Namen pruefen, Fehler ohne *…* (defvar/defparameter, dynvar.go) |
| `%class-instance?` | |
| `%cond-coerce` | Intern: Argument in Condition umwandeln (condition.lisp) |
| `%cond-get` | Intern: Key aus Property-Liste lesen |
| `%cond-slot` | Intern: Slot-Wert einer Condition |
| `%cond-subtype?` | Intern: Subtyp-Pruefung in der Condition-Hierarchie |
| `%cond-type?` | Intern: Typ-Pruefung einer Condition |
| `%cond?` | Intern: Pruefung ob Objekt eine Condition ist |
| `%cons-type` | Intern: type-of fuer Cons: Condition-, Struct- oder cons-Typ (types.lisp) |
| `%declare-special` | Intern: Name als special markieren (defvar/defparameter, dynvar.go) |
| `%deftype-check` | Intern: deftype-Name gegen eingebaute Typen, Structs, Conditions pruefen (types.lisp) |
| `%deftype-expand` | Intern: deftype-Expander mit Argumenten aufrufen (types.lisp) |
| `%file-shared?` | Intern: Datei bereits durch anderes System geladen (defsystem) |
| `%ganzzahl-pruefen` | Intern: (name n) → n; Fehler, wenn n keine Ganzzahl ist, auch bei 2.0 (Go: intArg) |
| `%generic-dispatch` | Intern: Methodendispatch der generischen Funktionen |
| `%generic-methods` | Intern: Methodenliste einer generischen Funktion |
| `%last-cons` | Intern: letzte Cons-Zelle einer Liste (cons_mutation.go) |
| `%list->vector` | Intern: Liste als neuer Vektor (fuer coerce) |
| `%list-length` | Intern: (l [name]) Laenge einer echten Liste, sonst Fehler unter name, Standard length (cons_mutation.go) |
| `%liste-pruefen` | Intern: (name x) → x; Fehler, wenn x weder Cons noch () ist, nur der Kopf (dolist, cons_mutation.go) |
| `%loop-acc` | Intern: loop-Akkumulator-Aktion + Familiencheck (loop.lisp) |
| `%loop-acc-kw?` | Intern: loop-Akkumulations-Schluesselwort? (loop.lisp) |
| `%loop-drop-nonkw` | Intern: loop-Parser: Formen bis Schluesselwort ueberspringen |
| `%loop-expand` | Intern: loop-Expansion ohne block nil (loop.lisp) |
| `%loop-for` | Intern: loop-Parser: for-Klausel (in/from) (loop.lisp) |
| `%loop-from` | Intern: loop-Parser: for-from/to/below/downto/by (loop.lisp) |
| `%loop-kw?` | Intern: loop-Klausel-Schluesselwort? (loop.lisp) |
| `%loop-parse` | Intern: loop-Parser: Klauseln -> let/while-Expansion (loop.lisp) |
| `%loop-take-nonkw` | Intern: loop-Parser: Formen bis Schluesselwort sammeln |
| `%loop-when` | Intern: loop-Parser: when/unless-Klausel (loop.lisp) |
| `%lower-ok?` | Intern: Untergrenze einer typep-Range pruefen (types.lisp) |
| `%make-list` | Intern: Kern von make-list ohne Ganzzahl-Pruefung (stdlib.lisp) |
| `%make-struct` | Intern: Konstruktor der defstruct-Instanzen |
| `%number-type` | Intern: type-of fuer Zahlen: integer oder float nach Zahlart, fragt integerp (types.lisp) |
| `%one-arg?` | Intern: Pruefung auf genau ein Argument (types.lisp) |
| `%pool-arbeiter` | Intern: Arbeiter-Schleife von pool-map (stdlib.lisp) |
| `%proper-length` | Intern: Laenge einer echten Liste, sonst -1 (Punkt-, Ringliste, Nicht-Liste) (types.lisp) |
| `%proper-list?` | Intern: Pruefung auf echte (nicht gepunktete) Liste (types.lisp) |
| `%reduce-fold` | Intern: Faltkern von reduce |
| `%remove-first` | Intern: erstes Vorkommen entfernen (unload-system) |
| `%setf-one` | Intern: einzelne setf-Zuweisung ausfuehren |
| `%setf-wrap` | Intern: Accessor-Kette um einen Place legen (setf auf cadr & Co.) |
| `%st-all` | Intern: subtypep-Teilergebnisse, alle muessen gelten (types.lisp) |
| `%st-bound` | Intern: Bereichsgrenze normalisieren (types.lisp) |
| `%st-bound-in?` | Intern: Grenze innerhalb einer anderen (types.lisp) |
| `%st-cons-free?` | Intern: eingebauter Typ ohne Schnitt mit cons (Untertyp von atom) (types.lisp) |
| `%st-deftype?` | Intern: ist die Typangabe ein deftype (types.lisp) |
| `%st-expand` | Intern: deftype-Angabe fuer subtypep expandieren (types.lisp) |
| `%st-ja/nein` | Intern: Wahrheitswert als sicheres subtypep-Ergebnis (types.lisp) |
| `%st-left` | Intern: subtypep mit zusammengesetzter linker Seite (types.lisp) |
| `%st-name-kind` | Intern: Typname einordnen: eingebaut, Struct, Condition (types.lisp) |
| `%st-names` | Intern: subtypep fuer zwei Typnamen (types.lisp) |
| `%st-range-bounds` | Intern: beide Grenzen eines Zahlbereichs (types.lisp) |
| `%st-range-in?` | Intern: Zahlbereich in Zahlbereich (types.lisp) |
| `%st-range?` | Intern: ist die Angabe ein Zahlbereich (types.lisp) |
| `%st-right` | Intern: subtypep mit zusammengesetzter rechter Seite (types.lisp) |
| `%st-some` | Intern: subtypep-Teilergebnisse, eines muss gelten (types.lisp) |
| `%st-unknown-compound` | Intern: not/satisfies/member/eql unentscheidbar, sonst Fehler (types.lisp) |
| `%strip-trailing-newlines` | Intern: abschliessende Newlines entfernen (shell-output) |
| `%struct-instance?` | Intern: Pruefung ob x eine Instanz des Structs name ist (types.lisp) |
| `%subtypep` | Intern: subtypep als Liste (sub? sicher?) (types.lisp) |
| `%symbol-type` | Intern: type-of fuer Symbole: boolean, keyword oder symbol (types.lisp) |
| `%sys-entry` | Intern: Systemeintrag aus *systems* holen |
| `%sys-get` | Intern: Key aus System-Property-Liste lesen |
| `%sys-loaded?` | Intern: System bereits geladen? |
| `%table-type` | |
| `%topo` | Intern: topologische Sortierung mit Zyklenerkennung (defsystem) |
| `%type-name-warnings` | Intern: WARN-Formen bei Typnamen-Kollisionen (defstruct/define-condition) (types.lisp) |
| `%type-start` | Intern: Einstiegstyp in *type-parents* fuer x (types.lisp) |
| `%typecase-clause` | Intern: typecase-Klausel in cond-Klausel uebersetzen (types.lisp) |
| `%typep-name` | Intern: typep-Aufloesung eines Typnamens: eingebaut, Struct, Condition (types.lisp) |
| `%typep-range` | Intern: typep fuer (integer lo hi) u. ae. (types.lisp) |
| `%typep-satisfies` | Intern: typep fuer (satisfies f) (types.lisp) |
| `%typep-spec` | Intern: typep-Dispatch ueber die Typangabe (or/and/not/member/eql/satisfies/Range/Name) (types.lisp) |
| `%upper-ok?` | Intern: Obergrenze einer typep-Range pruefen (types.lisp) |
| `%valid-bound?` | Intern: Pruefung ob eine typep-Range-Grenze gueltig ist (types.lisp) |
| `%vector->list` | Intern: Vektor als frische Liste (fuer coerce) |
| `%vector-length` | Intern: Laenge eines Vektors (fuer length) |
| `*` | Multiplikation aller Argumente; Ganzzahl-Ueberlauf ist ein Fehler |
| `*class-types*` | Registry (name (slot-namen)) der defclass-Klassen, fuer type-of/typep und SWANK-Inspector (stdlib.lisp) |
| `*condition-types*` | Registry der definierten Condition-Typen |
| `*deftypes*` | Registry (name expander) der deftype-Definitionen (types.lisp) |
| `*generic-registry*` | Hash-Table der generischen Funktionen |
| `*loaded-files*` | Liste der bereits geladenen Dateien (defsystem) |
| `*loaded-systems*` | Liste der geladenen Systeme (defsystem) |
| `*setf-cxr*` | setf-Places cadr/second & Co. als car/cdr-Kette (stdlib.lisp) |
| `*setf-expanders*` | Registry der setf-Expander |
| `*setf-mutators*` | |
| `*struct-types*` | Registry (name (slot-namen)) der definierten Structs, fuer type-of/typep und SWANK-Inspector (stdlib.lisp) |
| `*systems*` | Registry der definierten Systeme (defsystem) |
| `*type-parents*` | Typhierarchie (typ (direkte-obertypen …)); einzige Quelle fuer type-of/typep (types.lisp) |
| `+` | Addition aller Argumente; alle Ganzzahl → Ganzzahl, ein Float dabei → Float |
| `-` | Subtraktion (erstes minus Rest); (- x) negiert, (-) → Fehler |
| `/` | Division: alle Ganzzahl und teilbar → Ganzzahl, sonst Float ((/ 7 2) → 3.5); `(/ x)` ist `(/ 1 x)`; Fehler bei Division durch 0 |
| `/=` | numerisch paarweise verschieden (CL) |
| `1+` | n + 1 (CL) |
| `1-` | n - 1 (CL) |
| `<` | numerisch kleiner |
| `<=` | numerisch kleiner oder gleich |
| `=` | numerische Gleichheit nach Wert: (= 1 1.0) → t |
| `>` | numerisch größer |
| `>=` | numerisch größer oder gleich |
| `abs` | Absolutbetrag |
| `alist-get` | Wert zu Key aus Assoziationsliste oder nil |
| `alist-set` | Eintrag in Assoziationsliste setzen oder ersetzen |
| `alpha-char-p` | t, wenn Zeichen ein Buchstabe ist |
| `alphanumericp` | t, wenn Zeichen Buchstabe oder Ziffer ist |
| `any` | t, wenn mindestens ein Element das Praedikat erfuellt |
| `append` | Listen verketten; Atom als letztes Argument ergibt dotted pair |
| `apply` | Funktion aufrufen, letztes Argument wird als Liste gesplict |
| `aref` | Vektor-Element lesen (O(1)), Index 0..n-1 |
| `argv` | Kommandozeilenargumente des Prozesses als Liste |
| `arrayp` | t, wenn Array (= Vektor, nur eindimensional) |
| `aset` | Vektor-Element setzen, liefert den Wert; auch (setf (aref v i) x) |
| `ash` | arithmetischer Shift: (ash x n) = x·2^n, negatives n schiebt nach rechts (floor) |
| `assert` | Makro: (assert form [places datum args…]) Fehler, wenn form nil ergibt; datum als Format-String |
| `assoc` | erstes (key . val)-Paar aus Assoziationsliste (equal?) |
| `atom` | t, wenn x kein Cons ist |
| `atom?` | Alias fuer atom |
| `both-case-p` | t, wenn Zeichen Gross- und Kleinschreibung hat |
| `boundp` | |
| `browser-open` | URL im Browser oeffnen (detached) |
| `butlast` | (butlast l [n]): Liste ohne die letzten n Elemente (Default 1) |
| `caar` | (car (car x)) |
| `cadddr` | (car (cdr (cdr (cdr x)))) |
| `caddr` | (car (cdr (cdr x))) |
| `cadr` | (car (cdr x)) |
| `car` | erstes Element einer Liste |
| `cdar` | (cdr (car x)) |
| `cddr` | (cdr (cdr x)) |
| `cdr` | Restliste ohne erstes Element |
| `ceiling` | auf die naechste ganze Zahl aufrunden; 2 Werte (CL): Quotient, Rest |
| `chan-close` | Channel schliessen -> t; zweites Mal Fehler |
| `chan-closed?` | t nur wenn Channel geschlossen und leer |
| `chan-make` | Channel erzeugen (optional Puffergroesse n) |
| `chan-recv` | Wert aus Channel empfangen (blockierend, optional :timeout sek): (values x t); geschlossen+leer oder Timeout -> (values nil nil) |
| `chan-select` | erster liefernder Channel einer Liste: (values x t i); (values nil nil nil) bei Timeout oder wenn alle geschlossen; optional :timeout sek |
| `chan-send` | Wert in Channel senden (blockierend; geschlossener Channel -> Fehler) |
| `chan-try-recv` | nicht blockierend empfangen: (values x t) oder sofort (values nil nil) |
| `chan-try-send` | nicht blockierend senden: t gesendet, nil wenn Puffer voll |
| `char` | Zeichen an Index (Rune-Index), ausserhalb → Fehler mit Index und Laenge |
| `char-code` | Unicode-Codepunkt eines Zeichens |
| `char-downcase` | Zeichen als Kleinbuchstabe |
| `char-equal` | wie char=, ohne Gross-/Kleinschreibung |
| `char-greaterp` | wie char>, ohne Gross-/Kleinschreibung |
| `char-int` | wie char-code (Zeichen ohne Attribute) |
| `char-lessp` | wie char<, ohne Gross-/Kleinschreibung |
| `char-name` | Name des Zeichens (Space, Newline, Tab, Return) oder () |
| `char-not-equal` | wie char/=, ohne Gross-/Kleinschreibung |
| `char-not-greaterp` | wie char<=, ohne Gross-/Kleinschreibung |
| `char-not-lessp` | wie char>=, ohne Gross-/Kleinschreibung |
| `char-upcase` | Zeichen als Grossbuchstabe |
| `char/=` | t, wenn alle Zeichen paarweise verschieden (mehrstellig) |
| `char<` | t, wenn Zeichen streng aufsteigend (mehrstellig) |
| `char<=` | t, wenn Zeichen aufsteigend (mehrstellig) |
| `char=` | t, wenn alle Zeichen gleich (mehrstellig) |
| `char>` | t, wenn Zeichen streng absteigend (mehrstellig) |
| `char>=` | t, wenn Zeichen absteigend (mehrstellig) |
| `character` | Zeichen aus Zeichen oder String-Designator der Laenge 1 |
| `characterp` | t, wenn Zeichen |
| `check-type` | Typ zusichern: (check-type x integer) → () oder Fehler; optional Beschreibung |
| `clrhash` | Hash-Table leeren |
| `code-char` | Zeichen zum Codepunkt, ungueltig (negativ, > #x10FFFF, Surrogat) → () |
| `coerce` | Typumwandlung, unterstuetzt 'list und 'string |
| `complement` | Funktion, die das Praedikat negiert |
| `compose` | Funktion f(g(x)) |
| `concatenate` | Sequenzen verketten zu 'list oder 'vector |
| `cons` | neues Cons (x vor Liste) |
| `constantly` | Funktion, die stets x zurueckgibt |
| `copy-list` | flache Listenkopie (iterativ); Ringliste ist ein Fehler |
| `copy-seq` | flache Kopie gleichen Typs |
| `copy-tree` | tiefe Kopie (rekursiv); Ringliste ist ein Fehler |
| `count` | Anzahl passender Elemente (:test :key) |
| `count-if` | Anzahl Elemente mit Praedikat (:key) |
| `decf` | Makro: place um d (Default 1) vermindern |
| `defclass` | Klasse fuer Objekte mit Identitaet (Hashtabelle, setf in place) |
| `defgeneric` | generische Funktion definieren (Dispatch erstes Argument) |
| `define-condition` | Condition-Typ mit Slots definieren |
| `defined-in` | Liste der Symbole, die in der geladenen Datei definiert wurden |
| `defmethod` | Methode fuer generische Funktion definieren; Dispatch (var typ), typ = Struct, Klasse oder t |
| `defparameter` | globale Variable definieren, ueberschreibt immer; Name wird special (CL-Compat) |
| `defstruct` | Struktur definieren: erzeugt make-name, name-slot-Accessoren, name-p |
| `defstruct-resolve-name` | Intern: Namensaufloesung des defstruct-Makros |
| `defsystem` | System aus Dateien (:components) mit Abhaengigkeiten (:depends-on) definieren |
| `deftype` | Eigener Typname: (deftype ziffer () '(integer 0 9)), mit Parametern (deftype bis (&optional (n '*)) …) |
| `defvar` | globale Variable definieren, nur wenn ungebunden; Name wird special (dynamisch per let/progv) |
| `delete-bigfile` | Zeilen nach Nummer, Liste oder :dubletten entfernen -> Anzahl (delete-bigfile ein aus was) |
| `digit-char` | Ziffer zum Gewicht in radix (Default 10) oder () |
| `digit-char-p` | Ziffernwert in radix (Default 10) oder () |
| `directory-files` | sortierte Namen in dir, optional Glob-Muster; Verzeichnisse mit / |
| `documentation` | Docstring einer defun/defmacro abfragen ('function) |
| `dolist` | Makro: ueber Liste iterieren, Ergebnisform () |
| `dotimes` | Makro: var von 0 bis n-1 wiederholen |
| `drop` | Liste ohne die ersten n Elemente |
| `elt` | Element einer Liste/eines Vektors an Index |
| `env-symbols` | Liste aller Root-Environment-Symbole |
| `environ` | Umgebungsvariablen als Assoziationsliste |
| `eq` | Pointer-Identitaet; Symbole sind interniert, Zahlen/Strings nicht |
| `eq?` | Alias fuer eq |
| `eql` | wie eq, aber Zahlen mit gleicher Zahlart und gleichem Wert gelten als eql: (eql 1 1.0) → () |
| `equal?` | strukturelle Gleichheit (rekursiv); Zahlen wie eql: (equal? 1 1.0) → () |
| `err-write` | String auf stderr schreiben |
| `error` | Laufzeitfehler signalisieren (faengbar mit catch) |
| `etypecase` | wie typecase, ohne Treffer ein Fehler |
| `evenp` | t wenn ganze Zahl n gerade ist (CL), sonst Fehler bei Nicht-Ganzzahl |
| `every` | (every p s1 s2 …): t, wenn p fuer alle Elemente gilt; Ende bei der kuerzesten Sequenz |
| `exit` | Prozess mit Exit-Code beenden (Default 0) |
| `exp` | e hoch x |
| `expt` | basis hoch exp, auch negativ und gebrochen; Ganzzahl hoch Ganzzahl ≥ 0 → Ganzzahl, sonst Float |
| `file-append` | Inhalte an Datei anhaengen |
| `file-delete` | Datei loeschen |
| `file-exists?` | t, wenn Datei existiert |
| `file-read` | Dateiinhalt als String lesen |
| `file-stat` | Assoziationsliste mit size und mtime oder nil |
| `file-write` | Inhalte in Datei schreiben (ueberschreibt) |
| `filter` | Elemente, fuer die das Praedikat wahr ist |
| `find` | erstes passendes Element (:test :key) |
| `find-all` | alle Vorkommen von item (Default-Test equal?) |
| `find-bigfile` | Zeilen einer grossen Datei per Regex suchen: ((nr text) ...), mit :aus in Datei -> Anzahl (rg) |
| `find-if` | erstes Element mit Praedikat (:key) |
| `first` | Alias fuer car |
| `flatten` | rekursiv flache Liste; leere Teillisten fallen weg |
| `float` | Zahl als Float: (float 3) → 3.0 |
| `floatp` | t, wenn Float (float64); (floatp 3) → () |
| `floor` | zur naechsten ganzen Zahl abrunden; Ergebnis ist eine Ganzzahl |
| `for-each` | Funktion auf jedes Element anwenden, Ergebnis nil |
| `format` | CL-FORMAT-Engine (HyperSpec 22.3); Ziel nil=String, t=stdout |
| `format-time` | Zeit als String, strftime-Direktiven (%F %T …); Ortszeit oder :utc |
| `fourth` | Alias fuer cadddr |
| `fprintf` | C-Format in Datei (append) oder Systemstream "stdout"/"stderr" schreiben |
| `funcall` | Funktion mit Argumenten aufrufen |
| `ga-calc` | Fitness parallel berechnen, Population absteigend sortieren |
| `ga-create` | genetischen Algorithmus erzeugen (typ gen-len gen-par fitness-fn) |
| `ga-cross` | Crossover mit Blockgroesse codist |
| `ga-init` | Population mit Zufallswerten initialisieren |
| `ga-mut` | jedes Gen mit Wahrscheinlichkeit mutf mutieren |
| `ga-print` | Population formatiert ausgeben (lines steuert Umfang) |
| `ga-result` | Fitness-Scores als sortierte Liste |
| `ga-select` | die besten keep Genome behalten |
| `ga?` | Pruefung ob GA-Handle |
| `gcd` | groesster gemeinsamer Teiler |
| `gensym` | eindeutiges Symbol fuer Makros |
| `get-file-path` | Pfad aufloesen wie load (Projekt, dann Library-Orte) |
| `get-universal-time` | Sekunden seit 1.1.1900 00:00 UTC |
| `get-working-directory` | aktuelles Arbeitsverzeichnis |
| `getenv` | Wert einer Umgebungsvariablen oder nil |
| `getf` | Wert zu Key aus Property-Liste oder default |
| `gethash` | Hash-Lookup: liefert Wert und t/nil als Gefunden-Indikator |
| `gets` | eine Zeile von stdin lesen |
| `graphic-char-p` | t, wenn Zeichen druckbar (kein Steuerzeichen) |
| `handler-case` | Conditions und Laufzeitfehler typbasiert abfangen |
| `hash-table-count` | Anzahl der Eintraege |
| `hash-table-p` | Pruefung ob Hash-Table |
| `http-port` | tatsaechlich gebundenen Port liefern |
| `http-serve` | HTTP-Server starten (host Default 127.0.0.1, port 0=freier Port) |
| `http-static` | Verzeichnis unter URL-Pfad mounten (kein Directory-Listing) |
| `http-stop` | Graceful Shutdown, idempotent |
| `http-upload` | POST-Endpoint fuer Multipart-Uploads; handler(dateiname, inhalt) |
| `http-wait` | blockieren bis http-stop/SIGINT oder :idle-exit |
| `identity` | Argument unverändert zurueckgeben |
| `ignore-errors` | Makro: bei Fehler nil statt Fehler liefern |
| `incf` | Makro: place um d (Default 1) erhoehen |
| `insert-bigfile` | Text nach Zeile n einfuegen, 0 = ganz vorn (insert-bigfile ein aus n text) |
| `integerp` | t, wenn Ganzzahl (int64); (integerp 3.0) → () |
| `intern` | interniertes Symbol zum String liefern |
| `iota` | Liste (0 1 ... n-1) |
| `json-encode` | Wert als JSON-String: Hash-Tabelle->Objekt, Liste->Array, ()->[], :null/:false |
| `json-parse` | JSON-Text lesen: Objekt->Hash-Tabelle (equal), Array->Liste, null->:null, false->() |
| `last` | letztes Element einer Liste |
| `length` | Elementzahl einer Liste bzw. Zeichenzahl eines Strings |
| `lisp-error-msg` | :msg-Slot einer Condition liefern |
| `lisp-implementation-version` | Version von golisp2 als String (CL) |
| `list` | Liste aus den Argumenten erzeugen |
| `list->string` | Liste von Zeichen zu einem String |
| `list-tail` | n-ten Rest der Liste |
| `list?` | t, wenn Liste oder nil |
| `load-system` | System topologisch sortiert laden (Abhaengigkeiten zuerst) |
| `loaded-systems` | Liste der geladenen Systeme |
| `lock-make` | Mutex fuer lock erzeugen |
| `log` | natuerlicher Logarithmus, x > 0 |
| `loop` | Iteration (CL-Praxis-Kern): for/repeat/when/collect/sum/... (loop.lisp) |
| `lower-case-p` | t, wenn Kleinbuchstabe mit Grossbuchstaben-Gegenstueck |
| `make-array` | Vektor der Laenge n anlegen, :initial-element (Default ()) |
| `make-hash-table` | thread-sichere Hash-Table erzeugen |
| `make-list` | Liste mit n Elementen (:initial-element) |
| `make-sandbox` | Sandbox fuer KI-Code: eigene Root-Umgebung mit Whitelist (:zeitlimit Sek., Default 10; :erlaube '(name ...)) |
| `map` | Funktion ueber Sequenzen, Ergebnis 'list/'vector/nil |
| `mapcar` | Funktion elementweise anwenden, Ergebnisliste (first-class, #' moeglich) |
| `maphash` | Funktion (key wert) auf jeden Hash-Eintrag anwenden |
| `max` | groesste Zahl |
| `maxima-close` | Maxima-Session beenden (maxima-close session) |
| `maxima-eval` | Ausdruck an Maxima-Session senden, Ergebnis als String (maxima-eval session expr [timeout]) |
| `maxima-open` | Maxima-Session starten (externer Prozess, Zustand bleibt erhalten) |
| `member` | Restliste ab erstem Treffer, &key test test-not key (Default equal?) |
| `memstats` | Go-Runtime-Memory-Statistiken als Assoziationsliste |
| `merge-bigfiles` | sortierte Dateien mischen, Schluesselwoerter wie sort-bigfile (GNU sort) |
| `min` | kleinste Zahl |
| `minusp` | CL-Name fuer negative? |
| `mod` | Rest wie CL: abgerundet, Vorzeichen des Divisors ((mod -3 2) → 1) |
| `name-char` | Zeichen zum Namen (String-Designator, Gross-/Kleinschreibung egal) oder () |
| `nconc` | Listen destruktiv aneinanderhaengen, ()-Argumente uebersprungen |
| `negative?` | t, wenn kleiner 0 |
| `nil` | NIL-Konstante (Singleton, MakeNil) |
| `notany` | (notany p s1 s2 …): t, wenn p fuer kein Element wahr ist; Ende bei der kuerzesten Sequenz |
| `notevery` | (notevery p s1 s2 …): t, wenn p fuer nicht alle Elemente gilt; Ende bei der kuerzesten Sequenz |
| `now` | Unix-Sekunden (seit 1970) als Float |
| `nth` | n-tes Element (0-basiert); n muss eine Ganzzahl sein |
| `nthcdr` | n-ter Rest der Liste ohne Kopie, ueber das Ende () |
| `null` | t, wenn nil |
| `null?` | Alias fuer null |
| `number->string` | Zahl in String umwandeln |
| `number?` | t, wenn Zahl |
| `oddp` | t wenn ganze Zahl n ungerade ist (CL), sonst Fehler bei Nicht-Ganzzahl |
| `pair?` | t, wenn Cons |
| `parse-float` | String strikt als Float parsen ((parse-float "42") → 42.0), Fehler bei ungueltigem Format |
| `parse-int` | String strikt als Ganzzahl parsen, Fehler bei ungueltigem Format |
| `pg-close` | PostgreSQL-Verbindung schliessen |
| `pg-connect` | PostgreSQL-Verbindung oeffnen (Connection-String) |
| `pg-exec` | schreibendes SQL, betroffene Zeilen zurueck; Hash-Tabelle als Parameter wird JSON |
| `pg-query` | SELECT, Liste von Zeilen als Assoziationslisten; json/jsonb als Hash-Tabelle |
| `plusp` | CL-Name fuer positive? |
| `pool-map` | wie mapcar, hoechstens n Aufrufe gleichzeitig; Reihenfolge bleibt, Fehler → (:error text) an der Stelle |
| `pop` | Makro: erstes Element aus Liste in var/Place entfernen und liefern |
| `position` | Index des ersten passenden Elements (:test :key) |
| `position-if` | Index des ersten Elements mit Praedikat (:key) |
| `positive?` | t, wenn groesser 0 |
| `print` | Werte ohne Newline auf stdout, letztes Argument zurueck |
| `printf` | C-Format direkt auf stdout ausgeben |
| `println` | Werte mit Newline auf stdout, letztes Argument zurueck |
| `push` | Makro: wert vor Liste in var/Place einfuegen, liefert die neue Liste |
| `puthash` | Hash-Eintrag setzen: (puthash key tabelle wert) |
| `random` | Zufallszahl; ohne n Float aus [0, 1), mit n aus [0, n): Ganzzahl n → Ganzzahl, Float n → Float |
| `randomlist` | Zufaellige Permutation von (0 1 ... n-1) = (shuffle (iota n)) |
| `read` | String in Lisp-Datenstruktur parsen; leer/nur Kommentar → Fehler `read: end-of-file` |
| `read-line` | eine Zeile von stdin lesen |
| `redef-log` | Ringpuffer der Redefinitionen |
| `redef-log-clear` | Redefinitions-Log leeren |
| `redefine-policy` | Redefinitions-Politik setzen/lesen: allow, warn (Default), error |
| `reduce` | Liste falten: (reduce f seq :initial-value ...)  |
| `regex-find` | erster Regex-Treffer oder (); 2. Wert: Liste der Gruppen |
| `regex-find-all` | alle Regex-Treffer als Liste |
| `regex-match` | Regex passt irgendwo im String? (regex-match re s) → t/() |
| `regex-replace` | alle Regex-Treffer ersetzen, $1/${name} fuer Gruppen |
| `regex-split` | String an Regex-Treffern trennen |
| `register-setf-expander` | setf-Expander fuer eigenen Accessor registrieren |
| `register-setf-mutator` | setf-Mutator fuer Accessor auf Objekt mit Identitaet registrieren |
| `rem` | Rest Richtung Null wie CL, Vorzeichen des Dividenden ((rem -3 2) → -1) |
| `remainder` | Scheme-Name fuer rem |
| `remhash` | Hash-Eintrag entfernen |
| `remove` | alle Vorkommen von item entfernen, &key test test-not key (Default equal?) |
| `remove-duplicates` | Duplikate entfernen (erstes Vorkommen bleibt) |
| `remove-if` | Elemente entfernen, fuer die Praedikat wahr ist |
| `remove-if-not` | Elemente behalten, fuer die Praedikat wahr ist |
| `rest` | Alias fuer cdr |
| `reverse` | Liste umdrehen |
| `round` | auf naechste ganze Zahl runden, Rundung-zum-Geraden bei .5 (CL); 2 Werte: Quotient, Rest |
| `rplaca` | Car einer Cons-Zelle aendern (in place), liefert die Zelle |
| `rplacd` | Cdr einer Cons-Zelle aendern (in place), liefert die Zelle |
| `sandbox-eval` | Form oder String (alle Formen) in der Sandbox auswerten, Wert der letzten; Zeitlimit gilt auch in Callbacks und Goroutinen |
| `second` | Alias fuer cadr |
| `set-difference` | Elemente von a ohne die aus b |
| `set-nth` | Kopie mit n-tem Element ersetzt |
| `set-working-directory` | Arbeitsverzeichnis wechseln |
| `setf` | generalisierte Zuweisung: Variablen, (car/cdr/nth lst) in place, (gethash key tbl), struct-Slots |
| `shell-assoc` | passendes Paar aus Assoziationsliste suchen (Shell-Output-Parsing) |
| `shell-output` | stdout von /bin/sh -c cmd als String; Exit != 0 -> Fehler |
| `shuffle` | neue Liste mit den Elementen in zufaelliger Reihenfolge (Fisher-Yates) |
| `signal` | Condition des definierten Typs signalisieren (:msg ...) |
| `sigo` | Prompt an sigoREST senden, Antwort als String |
| `sigo*` | Wie sigo, Ergebnis als Hash-Tabelle (text, model, finish-reason, Tokens, cost-usd, elapsed) |
| `sigo-budget` | Tageslimit und -verbrauch von sigoREST (/api/budget) als Hash-Tabelle |
| `sigo-costs` | Kosten seit/bis (Unix-Sekunden) aus /api/costs als Hash-Tabelle |
| `sigo-host` | sigoREST-Host setzen oder lesen |
| `sigo-model-info` | Modell-Infos aus /api/models (Preise USD/1M Tokens, 0 = unbekannt), alle oder per id/shortcode |
| `sigo-models` | Liste der verfuegbaren sigoREST-Modelle |
| `sigo-reference` | Eingebettete KI-Kurzreferenz (Default-Vorspann von sigo) |
| `sigo-request` | Chat-Request als Hash-Tabelle (Whitelist), Antwort als Hash-Tabelle plus elapsed |
| `sigo-system-prompt` | Vorspann fuer sigo lesen, setzen oder mit leerem String leeren |
| `sigo-usage` | Summe der sigo-Tokens, -Kosten und -Antwortzeit seit Start/Reset, plus calls |
| `sigo-usage-reset` | sigo-usage-Summen auf 0 setzen |
| `sleep` | Millisekunden pausieren |
| `slurp` | stdin komplett als String lesen |
| `some` | erster wahrer Wert des Praedikats |
| `sort` | Liste oder Vektor nach Vergleich sortieren (neue Sequenz) |
| `sort-bigfile` | grosse Datei zeilenweise sortieren (:art :feld :trenner :absteigend; GNU sort) |
| `spawn` | fn ohne Argumente in neuer Goroutine starten, sofort Ergebnis-Channel mit (:ok wert) oder (:error text) |
| `sprintf` | C-Format in String umwandeln |
| `sqrt` | Quadratwurzel, immer Float: (sqrt 16) → 4.0 |
| `square` | x quadrieren |
| `sscanf` | String nach C-scanf-Muster parsen, Liste der Werte |
| `standard-char-p` | t, wenn eines der 96 CL-Standardzeichen |
| `string` | String-Designator: Zeichen → Ein-Zeichen-String, String → derselbe, Symbol → Name |
| `string->list` | String in Liste von Zeichen: "ab" → (#\a #\b) |
| `string->number` | String als Zahl parsen: "42" → Ganzzahl, "42.0" → Float |
| `string-append` | Strings verketten |
| `string-contains` | t, wenn Teilstring enthalten |
| `string-downcase` | in Kleinbuchstaben umwandeln |
| `string-find` | Position des ersten Vorkommens oder nil |
| `string-join` | Liste von Strings mit Trenner (Pflicht) verbinden |
| `string-length` | Zeichenanzahl (Runes) |
| `string-replace` | alle Vorkommen ersetzen |
| `string-split` | an Trenner (woertlich, leere Felder bleiben) oder an Whitespace trennen |
| `string-trim` | fuehrende und abschliessende Leerzeichen entfernen; (string-trim menge str): Zeichen aus menge |
| `string-upcase` | in Grossbuchstaben umwandeln |
| `string/=` | Index der ersten Abweichung, () bei Gleichheit |
| `string<` | Index der ersten Abweichung, wenn kleiner, sonst () |
| `string<=` | wie string<, bei Gleichheit die Laenge |
| `string=` | t, wenn String-Designatoren zeichenweise gleich |
| `string>` | Index der ersten Abweichung, wenn groesser, sonst () |
| `string>=` | wie string>, bei Gleichheit die Laenge |
| `string?` | t, wenn String |
| `subseq` | Teilsequenz gleichen Typs |
| `substring` | Teilstring von start (inklusive) bis end (exklusive) |
| `subtypep` | Untertyp-Prüfung, zwei Werte: (subtypep 'integer 'number) → t t; unentscheidbar → () () |
| `symbol->string` | Symbolname als String |
| `symbol-name` | Symbolname als String |
| `symbol?` | t, wenn Symbol |
| `system` | Shell-Kommando ausfuehren, Exit-Code zurueck |
| `system-symbols` | Symbole, die ein System definiert hat |
| `t` | T-Konstante (Singleton) |
| `take` | erste n Elemente |
| `third` | Alias fuer caddr |
| `trace` | Live-Tracing einer Funktion aktivieren: Aufruf und Ergebnis auf stderr |
| `trace?` | t, wenn Funktion gerade getraced wird |
| `truncate` | Richtung Null runden; 2 Werte (CL): Quotient, Rest |
| `type-of` | Typ eines Werts als Symbol (integer, string, cons, Struct-/Condition-Name …) |
| `typecase` | Verzweigung nach Typ: (typecase x (integer …) ((or string symbol) …) (otherwise …)) |
| `typep` | Typprüfung: (typep x 'number), (or …), (and …), (not …), (member …), (satisfies f), (integer lo hi) |
| `union` | Vereinigungsmenge zweier Listen |
| `unless` | Makro: body nur auswerten, wenn test falsch ist |
| `unload-system` | System aus Ladestatistik entfernen (Definitionen bleiben) |
| `untrace` | Tracing deaktivieren |
| `upper-case-p` | t, wenn Grossbuchstabe mit Kleinbuchstaben-Gegenstueck |
| `values` | mehrere Werte liefern; Verwender sehen den Hauptwert |
| `vector` | Vektor aus den Argumenten |
| `vector-pop` | letztes Element entfernen und liefern |
| `vector-push-extend` | Element anhaengen, liefert dessen Index |
| `vectorp` | t, wenn Vektor |
| `warn` | Warnung ausgeben, Auswertung laeuft weiter |
| `webserv` | Web-Bootstrap: HTTP-Server plus boot.js plus Browser (:html/:htmlpath Pflicht) |
| `when` | Makro: body nur auswerten, wenn test wahr ist |
| `ws-call` | JS im Browser des Clients aufrufen, blockiert auf Ergebnis (:timeout) |
| `ws-clients` | Liste der verbundenen Client-IDs |
| `ws-emit` | Server-Push an alle Clients, Anzahl Empfaenger zurueck |
| `ws-emit-to` | Server-Push an einzelne Client-ID |
| `ws-eval` | JS-Code an alle Clients feuern, ohne auf Ergebnis zu warten |
| `ws-export` | Funktion als browser-aufrufbare Operation exportieren (golisp.call) |
| `ws-unexport` | exportierte Operation entfernen |
| `zero?` | t, wenn gleich 0 |
| `zerop` | CL-Name fuer zero? |
| `zip` | zwei Listen elementweise zu Paaren verbinden |

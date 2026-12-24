;; ********************************************************************
;; lib/swank/swank.lisp – SWANK protocol handlers for GoLisp.
;; Autor    : Gerhard Quell - gquell@skequell.de
;; CoAutor  : claude sonnet 4.6
;; Copyright: 2026 Gerhard Quell - SKEQuell
;; Erstellt : 20260618
;; ********************************************************************

;; Redirect REPL output to Emacs.
(set! print swank-print)
(set! println swank-println)

;; === Built-in Arglist Registry =====================================
;; Autodoc / operator-arglist zeigen diese Arglisten fuer eingebaute
;; FUNC-Primitiven, da diese keine Lambda-Parameterliste besitzen.
;; Schluessel sind Strings, damit (assoc name ...) mit dem vom Protokoll
;; gelieferten String-Namen funktioniert.

(defparameter *swank-built-in-arglists*
  '(("+" . "(+ &rest numbers)")
    ("-" . "(- x &rest numbers)")
    ("*" . "(* &rest numbers)")
    ("/" . "(/ x y)")
    ("mod" . "(mod x y)")
    ("rem" . "(rem x y)")
    ("remainder" . "(remainder x y)")
    ("abs" . "(abs x)")
    ("random" . "(random &optional n)")
    ("=" . "(= x y)")
    ("<" . "(< x y)")
    (">" . "(> x y)")
    (">=" . "(>= x y)")
    ("<=" . "(<= x y)")
    ("equal?" . "(equal? x y)")
    ("eq" . "(eq x y)")
    ("eq?" . "(eq? x y)")
    ("string?" . "(string? x)")
    ("number?" . "(number? x)")
    ("list?" . "(list? x)")
    ("symbol?" . "(symbol? x)")
    ("atom?" . "(atom? x)")
    ("null?" . "(null? x)")
    ("car" . "(car list)")
    ("cdr" . "(cdr list)")
    ("cons" . "(cons x y)")
    ("atom" . "(atom x)")
    ("null" . "(null x)")
    ("list" . "(list &rest args)")
    ("append" . "(append &rest lists)")
    ("apply" . "(apply fn arg1 ... list)")
    ("funcall" . "(funcall fn arg1 ...)")
    ("print" . "(print &rest args)")
    ("println" . "(println &rest args)")
    ("read" . "(read &optional string)")
    ("string-length" . "(string-length str)")
    ("string-append" . "(string-append &rest strs)")
    ("substring" . "(substring str start end)")
    ("string-upcase" . "(string-upcase string-designator)")
    ("string-downcase" . "(string-downcase string-designator)")
    ("string->number" . "(string->number str)")
    ("number->string" . "(number->string n)")
    ("string->list" . "(string->list str) => Liste von Zeichen")
    ("list->string" . "(list->string zeichenliste)")
    ("string" . "(string x)")
    ("char" . "(char str index)")
    ("characterp" . "(characterp x)")
    ("char-code" . "(char-code zeichen)")
    ("char-int" . "(char-int zeichen)")
    ("code-char" . "(code-char code)")
    ("char=" . "(char= zeichen &rest zeichen)")
    ("char<" . "(char< zeichen &rest zeichen)")
    ("char/=" . "(char/= zeichen &rest zeichen)")
    ("char>" . "(char> zeichen &rest zeichen)")
    ("char<=" . "(char<= zeichen &rest zeichen)")
    ("char>=" . "(char>= zeichen &rest zeichen)")
    ("char-equal" . "(char-equal zeichen &rest zeichen)")
    ("char-not-equal" . "(char-not-equal zeichen &rest zeichen)")
    ("char-lessp" . "(char-lessp zeichen &rest zeichen)")
    ("char-greaterp" . "(char-greaterp zeichen &rest zeichen)")
    ("char-not-greaterp" . "(char-not-greaterp zeichen &rest zeichen)")
    ("char-not-lessp" . "(char-not-lessp zeichen &rest zeichen)")
    ("char-upcase" . "(char-upcase zeichen)")
    ("char-downcase" . "(char-downcase zeichen)")
    ("alpha-char-p" . "(alpha-char-p zeichen)")
    ("digit-char-p" . "(digit-char-p zeichen &optional radix)")
    ("alphanumericp" . "(alphanumericp zeichen)")
    ("upper-case-p" . "(upper-case-p zeichen)")
    ("lower-case-p" . "(lower-case-p zeichen)")
    ("both-case-p" . "(both-case-p zeichen)")
    ("graphic-char-p" . "(graphic-char-p zeichen)")
    ("standard-char-p" . "(standard-char-p zeichen)")
    ("digit-char" . "(digit-char gewicht &optional radix)")
    ("char-name" . "(char-name zeichen)")
    ("name-char" . "(name-char name)")
    ("character" . "(character x)")
    ("string-replace" . "(string-replace str old new)")
    ("string-trim" . "(string-trim [zeichenmenge] str)")
    ("string-contains" . "(string-contains str sub)")
    ("string=" . "(string= a b)")
    ("string/=" . "(string/= a b) => index | nil")
    ("string<" . "(string< a b) => index | nil")
    ("string>" . "(string> a b) => index | nil")
    ("string<=" . "(string<= a b) => index | nil")
    ("string>=" . "(string>= a b) => index | nil")
    ("string-split" . "(string-split str &optional sep)")
    ("regex-match" . "(regex-match regex str)")
    ("regex-find" . "(regex-find regex str) => match, groups")
    ("regex-find-all" . "(regex-find-all regex str)")
    ("regex-replace" . "(regex-replace regex str replacement)")
    ("regex-split" . "(regex-split regex str)")
    ("make-array" . "(make-array n &key initial-element)")
    ("vector" . "(vector &rest objects)")
    ("aref" . "(aref vector index)")
    ("aset" . "(aset vector index value)")
    ("vector-push-extend" . "(vector-push-extend value vector)")
    ("vector-pop" . "(vector-pop vector)")
    ("vectorp" . "(vectorp x)")
    ("arrayp" . "(arrayp x)")
    ("elt" . "(elt sequence index)")
    ("subseq" . "(subseq sequence start &optional end)")
    ("copy-seq" . "(copy-seq sequence)")
    ("concatenate" . "(concatenate result-type &rest sequences)")
    ("map" . "(map result-type function &rest sequences)")
    ("some" . "(some predicate &rest sequences)")
    ("find" . "(find item sequence &key test key)")
    ("find-if" . "(find-if predicate sequence &key key)")
    ("position" . "(position item sequence &key test key)")
    ("position-if" . "(position-if predicate sequence &key key)")
    ("count" . "(count item sequence &key test key)")
    ("count-if" . "(count-if predicate sequence &key key)")
    ("remove-duplicates" . "(remove-duplicates list)")
    ("eql" . "(eql a b)")
    ("string-join" . "(string-join list sep)")
    ("json-parse" . "(json-parse text)")
    ("json-encode" . "(json-encode value)")
    ("error" . "(error msg)")
    ("trap" . "(trap body handler)")
    ("gensym" . "(gensym)")
    ("file-write" . "(file-write filename &rest contents)")
    ("file-append" . "(file-append filename &rest contents)")
    ("file-read" . "(file-read filename)")
    ("file-exists?" . "(file-exists? filename)")
    ("file-delete" . "(file-delete filename)")
    ("directory-files" . "(directory-files dir &optional pattern)")
    ("find-bigfile" . "(find-bigfile regex ein &key aus)")
    ("sort-bigfile" . "(sort-bigfile ein aus &key art feld trenner absteigend)")
    ("merge-bigfiles" . "(merge-bigfiles dateien aus &key art feld trenner absteigend)")
    ("insert-bigfile" . "(insert-bigfile ein aus n text)")
    ("delete-bigfile" . "(delete-bigfile ein aus zeilen)")
    ("chan-make" . "(chan-make &optional size)")
    ("chan-send" . "(chan-send ch value)")
    ("chan-recv" . "(chan-recv ch &key timeout)")
    ("chan-try-recv" . "(chan-try-recv ch)")
    ("chan-try-send" . "(chan-try-send ch value)")
    ("chan-close" . "(chan-close ch)")
    ("chan-closed?" . "(chan-closed? ch)")
    ("chan-select" . "(chan-select chans &key timeout)")
    ("spawn" . "(spawn fn)")
    ("pool-map" . "(pool-map n fn list)")
    ("lock-make" . "(lock-make)")
    ("sigo" . "(sigo prompt &optional model session-id host)")
    ("sigo-models" . "(sigo-models)")
    ("sigo-host" . "(sigo-host &optional host)")
    ("sigo*" . "(sigo* prompt &optional model session-id host)")
    ("sigo-request" . "(sigo-request request &optional host)")
    ("sigo-costs" . "(sigo-costs &optional since until)")
    ("sigo-budget" . "(sigo-budget)")
    ("sigo-model-info" . "(sigo-model-info &optional model)")
    ("sigo-system-prompt" . "(sigo-system-prompt &optional text)")
    ("sigo-reference" . "(sigo-reference)")
    ("sigo-usage" . "(sigo-usage)")
    ("sigo-usage-reset" . "(sigo-usage-reset)")
    ("type-of" . "(type-of x)")
    ("typep" . "(typep x type-spec)")
    ("typecase" . "(typecase key (type form...)... [(otherwise form...)])")
    ("etypecase" . "(etypecase key (type form...)...)")
    ("check-type" . "(check-type place type-spec &optional description)")
    ("deftype" . "(deftype name lambda-list &body body)")
    ("subtypep" . "(subtypep type1 type2) => subtype-p, valid-p")
    ("sleep" . "(sleep ms)")
    ("now" . "(now)")
    ("format-time" . "(format-time fmt &optional time :utc)")
    ("memstats" . "(memstats)")
    ("system" . "(system command)")
    ("shell-output" . "(shell-output command)")
    ("file-stat" . "(file-stat path)")
    ("shell-assoc" . "(shell-assoc key alist)")
    ("symbol->string" . "(symbol->string sym)")
    ("pg-connect" . "(pg-connect conn-str)")
    ("pg-query" . "(pg-query conn query &rest params)")
    ("pg-exec" . "(pg-exec conn query &rest params)")
    ("pg-close" . "(pg-close conn)")))

(defun swank--built-in-arglist (name)
  (let ((key (if (symbol? name) (symbol->string name) name)))
    (let ((entry (assoc key *swank-built-in-arglists*)))
      (if (null entry) () (cdr entry)))))

;; === Symbol Description Registry ===================================
;; Statische Kurzbeschreibungen fuer describe-symbol. Erweiterbar zur
;; Laufzeit via (setq *swank-symbol-descriptions* ...).

(defparameter *swank-symbol-descriptions*
  '(("car" . "Gibt das erste Element einer Liste zurück.")
    ("cdr" . "Gibt den Rest einer Liste zurück.")
    ("cons" . "Konstruiert ein neues Paar (car . cdr).")
    ("list" . "Erzeugt eine Liste aus den Argumenten.")
    ("append" . "Konkateniert Listen (Common-Lisp-Semantik, variadisch).")
    ("apply" . "Wendet eine Funktion auf Argumente an.")
    ("eval" . "Wertet einen Ausdruck im globalen Environment aus.")
    ("print" . "Gibt Werte auf die Standardausgabe aus.")
    ("println" . "Gibt Werte mit Zeilenumbruch aus.")
    ("read" . "Liest einen Lisp-Ausdruck aus einem String.")
    ("sigo" . "Sendet einen Prompt an den sigoREST-Server.")
    ("sigo*" . "Wie sigo, liefert Hash-Tabelle mit Text, Tokens, Cache, Kosten und Antwortzeit.")
    ("sigo-request" . "Freier Chat-Request an sigoREST als Hash-Tabelle; Antwort als Hash-Tabelle.")
    ("sigo-system-prompt" . "Liest, setzt oder leert den Vorspann für sigo-Calls.")
    ("parfunc" . "Wertet Ausdrücke parallel aus und speichert die Ergebnisse.")
    ("trap" . "Fängt Lisp-Laufzeitfehler ab.")
    ("error" . "Löst einen Lisp-Laufzeitfehler aus.")
    ("gensym" . "Erzeugt ein eindeutiges Symbol.")
    ("defstruct" . "Definiert einen Struct (getaggte Liste, Wertsemantik: setf bindet neu).")
    ("defclass" . "Definiert eine Klasse: Objekte mit Identität (Hashtabelle), setf ändert in place. Keine Vererbung.")
    ("defgeneric" . "Deklariert eine generische Funktion (Single-Dispatch auf das erste Argument).")
    ("defmethod" . "Definiert eine Methode für Struct-, Klassen-Name oder t (Default).")
    ("register-setf-mutator" . "Registriert einen Setter, mit dem setf das Objekt in place ändert (ohne Neubindung).")))

(defun swank--static-description (name)
  (let ((entry (assoc name *swank-symbol-descriptions*)))
    (if (null entry) () (cdr entry))))

(defun swank--describe-symbol (name)
  (let ((cell (trap (eval (read name)) (lambda (err) ()))))
    (let ((type (if (null? cell) "unbound" (format nil "~a" (type-of cell))))
          (arglist (trap (swank--arglist name) (lambda (err) ())))
          (static (swank--static-description name)))
      (string-append
        "Symbol: " name "\n"
        "Typ: " type "\n"
        (if (null? arglist) "" (string-append "Arglist: " arglist "\n"))
        (if (null? static) "" (string-append "\n" static))))))

;; err aus trap ist meist schon Text; value-string würde ihn erneut quoten.
(defun swank--fehler-text (err) (if (string? err) err (swank--value-string err)))

;; swank--abort-mit-ort: Events für einen Fehler in Nutzercode. Vor dem
;; :abort steht der Fehlerort (zweites trap-Argument) als :write-string.
;; Die Aufrufkette endet an swank--eval1 — alles dahinter
;; sind Aufrufe aus dieser Datei, kein Code des Nutzers.
(defun swank--abort-mit-ort (err ort id)
  (let ((text (regex-replace "(?s)  aufgerufen von [^\n]*[(]swank--eval1 .*" ort ""))
        (ret  (list :return (list :abort (swank--fehler-text err)) id)))
    (if (equal? text "")
        (list ret)
        (list (list :write-string text) ret))))

(defun swank:describe-symbol (name id)
  (trap
    (let ((content (swank--describe-symbol name)))
      (list (list :return (list :ok (list :title name :content content)) id)))
    (lambda (err)
      (list (list :return (list :abort (swank--fehler-text err)) id)))))

(defun swank-dispatch (msg)
  (case (car msg)
    ((:emacs-rex)
     (let ((form (cadr msg))
           (pkg (caddr msg))
           (thread (cadddr msg))
           (id (car (cdr (cdr (cdr (cdr msg)))))))
       (handle-emacs-rex form pkg thread id)))
    (else (list (list :return (list :abort "unhandled message") 0)))))

(defun handle-emacs-rex (form pkg thread id)
  (let ((op (car form)))
    (cond
      ((equal? op 'swank:connection-info)
       (swank:connection-info id))
      ((equal? op 'swank:swank-require)
       (swank:swank-require id))
      ((equal? op 'swank:init-presentations)
       (swank:ok-nil id))
      ((equal? op 'swank:autodoc)
       (swank:autodoc form id))
      ((equal? op 'swank:operator-arglist)
       (swank:operator-arglist (cadr form) id))
      ((equal? op 'swank:describe-symbol)
       (swank:describe-symbol (cadr form) id))
      ((equal? op 'swank:swank-macroexpand-1)
       (swank:macroexpand-1 (cadr form) id))
      ((equal? op 'swank:swank-macroexpand)
       (swank:macroexpand-full (cadr form) id))
      ((equal? op 'swank:swank-macroexpand-all)
       (swank:macroexpand-all-handler (cadr form) id))
      ;; SLIMEs eigene expand-Familie (C-c C-m default). Wie macroexpand,
      ;; aber immer String-Return (sonst char-or-string-p nil in Emacs).
      ((equal? op 'swank:swank-expand-1)
       (swank:macroexpand-1 (cadr form) id))
      ((equal? op 'swank:swank-expand)
       (swank:macroexpand-full (cadr form) id))
      ;; swank-repl contrib nutzt eigenes Package-Prefix
      ((equal? op 'swank-repl:create-repl)
       (swank:create-repl id))
      ((equal? op 'swank-repl:listener-eval)
       (swank:listener-eval (cadr form) id))
      ((equal? op 'swank:simple-completions)
       (swank:simple-completions (cadr form) id))
      ((equal? op 'swank:completions)
       (swank:completions (cadr form) id))
      ((equal? op 'swank:load-file)
       (swank:load-file (cadr form) id))
      ((equal? op 'swank:compile-file-for-emacs)
       (swank:compile-file-for-emacs (cadr form) id))
      ((equal? op 'swank:compile-string-for-emacs)
       (swank:compile-string-for-emacs (cadr form) id))
      ((equal? op 'swank:find-definitions-for-emacs)
       (swank:find-definitions-for-emacs (cadr form) id))
      ;; Legacy-Prefix (Manuelle Tests)
      ((equal? op 'swank:create-repl)
       (swank:create-repl id))
      ((equal? op 'swank:listener-eval)
       (swank:listener-eval (cadr form) id))
      ;; Inspector (C-c I)
      ((equal? op 'swank:init-inspector)
       (swank:init-inspector (cadr form) id))
      ((equal? op 'swank:inspect-nth-part)
       (swank:inspect-nth-part (cadr form) id))
      ((equal? op 'swank:inspector-pop)
       (swank:inspector-pop id))
      ((equal? op 'swank:inspector-next)
       (swank:inspector-next id))
      ((equal? op 'swank:inspector-reinspect)
       (swank:inspector-reinspect id))
      ((equal? op 'swank:quit-inspector)
       (swank:quit-inspector id))
      ((equal? op 'swank:inspector-range)
       (swank:inspector-range (cadr form) (caddr form) id))
      ((equal? op 'swank:inspector-eval)
       (swank:inspector-eval (cadr form) id))
      ;; Unbekannte Ops: graceful leere Liste statt :abort. SLIME-Contribs
      ;; degradieren sauber; :abort wuerfe Sync-Eval-Fehler in Emacs.
      (else
       (swank:ok-nil id)))))

;; Generic OK-Stub: liefert echte leere Liste () als :ok-Wert.
;; Viele SLIME-Ops (autodoc, init-*) erwarten Liste, kein String.
(defun swank:ok-nil (id)
  (list (list :return (list :ok (list)) id)))

(defun swank:connection-info (id)
  (list (list :return
              (list :ok
                    (list :pid 0
                          :style :spawn
                          :encoding (list :coding-systems (list "utf-8-unix"))
                          :implementation (list :type "GoLisp"
                                                :version (lisp-implementation-version)
                                                :program "golisp")
                          :machine (list :instance "unknown")
                          :package (list :name "USER" :prompt "USER")
                          :features (list)
                          :version "0.2"))
              id)))

(defun swank:create-repl (id)
  (list (list :return (list :ok (list "USER" "USER")) id)
        (list :new-package "USER" "USER")))

;; Stub: keine Contribs implementiert. SLIME akzeptiert leere Liste
;; (geladene Module), Connect laeuft durch.
(defun swank:swank-require (id)
  (list (list :return (list :ok (list)) id)))

;; swank:simple-completions (prefix pkg) -> (:ok (matching-strings...)).
;; SLIME nutzt completion-table-dynamic, erwartet Liste von Strings.
(defun swank:simple-completions (prefix id)
  (let ((matches (swank--filter-prefix prefix (swank--symbols) (list))))
    (list (list :return (list :ok matches) id))))

(defun swank--filter-prefix (prefix syms acc)
  (if (null? syms)
      acc
      (let ((s (car syms)))
        (swank--filter-prefix
          prefix
          (cdr syms)
          (if (swank--prefix? prefix s) (append acc (list s)) acc)))))

(defun swank--prefix? (prefix s)
  (if (> (string-length prefix) (string-length s))
      ()
      (equal? prefix (substring s 0 (string-length prefix)))))

;; swank:completions (prefix pkg) -> (:ok ((name) (name)...)).
;; swank-c-p-c Contrib: Client destrukturiert (symbol-name classification
;; symbol) pro Element; fehlende = nil. Also 1-Element-Liste pro Match.
(defun swank:completions (prefix id)
  (let ((matches (swank--filter-prefix prefix (swank--symbols) (list))))
    (list (list :return (list :ok (swank--wrap-each matches (list))) id))))

(defun swank--wrap-each (lst acc)
  (if (null? lst)
      acc
      (swank--wrap-each (cdr lst) (append acc (list (list (car lst)))))))

;; swank:operator-arglist (name pkg) -> (:ok "(name args)") | (:ok ()).
;; C-c C-d C-a / company-docsig. Lambda/Macro zuerst, dann Built-in.
(defun swank:operator-arglist (name id)
  (let ((al (or (swank--arglist name) (swank--built-in-arglist name))))
    (list (list :return (list :ok al) id))))

;; swank:autodoc (raw-form :print-right-margin N) -> (:ok (string cache-p)).
;; Vereinfacht: Operator aus raw-form, Arglist zeigen (ohne Highlighting
;; des aktuellen Args). Lambda/Macro zuerst, dann Built-in.
(defun swank:autodoc (form id)
  (let* ((quoted (cadr form))
         (rawform (cadr quoted))
         (op (car rawform)))
    (let ((al (or (swank--arglist op) (swank--built-in-arglist op))))
      (if (null? al)
          (list (list :return (list :ok (list :not-available nil)) id))
          (list (list :return (list :ok (list al nil)) id))))))

;; swank:swank-macroexpand-1 (string) -> (:ok "<expanded>").
;; C-c C-m. Eine Expansion via GoLisp macroexpand-1-Spezialform.
(defun swank:macroexpand-1 (string id)
  (trap
    (let ((form (read string)))
      (let ((expanded (macroexpand-1 form)))
        (list (list :return (list :ok (swank--value-string expanded)) id))))
    (lambda (err)
      (list (list :return (list :abort (swank--fehler-text err)) id)))))

;; swank:swank-macroexpand / swank-expand (string) -> (:ok "<expanded>").
;; macroexpand expandiert wie CL bis kein Makroaufruf mehr übrig ist.
(defun swank:macroexpand-full (string id)
  (trap
    (let ((form (read string)))
      (let ((expanded (macroexpand form)))
        (list (list :return (list :ok (swank--value-string expanded)) id))))
    (lambda (err)
      (list (list :return (list :abort (swank--fehler-text err)) id)))))

;; swank:swank-macroexpand-all / swank-expand-all (string) -> (:ok "<expanded>").
;; Echte rekursive Expansion in alle Subformen via GoLisp macroexpand-all.
(defun swank:macroexpand-all-handler (string id)
  (trap
    (let ((form (read string)))
      (let ((expanded (macroexpand-all form)))
        (list (list :return (list :ok (swank--value-string expanded)) id))))
    (lambda (err)
      (list (list :return (list :abort (swank--fehler-text err)) id)))))

;; swank:load-file (filename) -> (:ok "<result>"). C-c C-l in Emacs.
;; Nutzt GoLisp load-Spezialform.
(defun swank:load-file (filename id)
  (trap
    (let ((result (eval (list (quote load) filename))))
      (list (list :return (list :ok (swank--value-string result)) id)))
    (lambda (err ort) (swank--abort-mit-ort err ort id))))

(defun swank:listener-eval (string id)
  (trap
    (let ((forms (swank--read-all string)))
      (let ((events (swank--eval-forms forms (list))))
        (append events (list (list :return (list :ok (list)) id)))))
    (lambda (err ort) (swank--abort-mit-ort err ort id))))

;; Wertet alle Formen, sammelt (:write-string "<wert>\n" :repl-result)
;; Events. eval ist Spezialform, daher Wrapper als echte FUNC.
(defun swank--eval1 (form) (eval form))

(defun swank--output-only-form? (form)
  (and (list? form)
       (not (null? form))
       (let ((op (car form)))
         (or (equal? op 'print)
             (equal? op 'println)
             (equal? op 'printf)
             (equal? op 'swank-print)
             (equal? op 'swank-println)
             (equal? op 'ga-print)
             (and (equal? op 'format)
                  (not (null? (cdr form)))
                  (equal? (cadr form) t))))))

(defun swank--eval-forms (forms acc)
  (if (null? forms)
      acc
      (let ((results (multiple-value-list (swank--eval1 (car forms)))))
        (if (swank--output-only-form? (car forms))
            (swank--eval-forms (cdr forms) acc)
            (swank--eval-forms
              (cdr forms)
              (append acc (list (list :write-string
                                      (swank--values-string results)
                                      :repl-result))))))))

;; Jeder Wert auf eigener Zeile, (values) → "; No values" (wie SBCL).
(defun swank--values-string (vals)
  (if (null? vals)
      "; No values\n"
      (apply string-append
             (mapcar (lambda (v) (string-append (swank--value-string v) "\n")) vals))))

;; swank--eval-forms-silently: wie swank--eval-forms, aber ohne
;; :write-string Events. Für compile-string-for-emacs.
(defun swank--eval-forms-silently (forms)
  (if (null? forms)
      ()
      (begin
        (swank--eval1 (car forms))
        (swank--eval-forms-silently (cdr forms)))))

;; swank:compile-file-for-emacs (filename) -> (:ok (:filename ...)).
;; C-c C-k in Emacs. GoLisp hat keinen Compiler, daher ist "kompilieren"
;; synonym zu "laden".
(defun swank:compile-file-for-emacs (filename id)
  (trap
    (let ((result (eval (list (quote load) filename))))
      (list (list :return (list :ok (list :filename filename
                                          :result (swank--value-string result))) id)))
    (lambda (err ort) (swank--abort-mit-ort err ort id))))

;; swank:compile-string-for-emacs (string) -> (:ok t).
;; Wertet alle Formen im String still aus.
(defun swank:compile-string-for-emacs (string id)
  (trap
    (let ((forms (swank--read-all string)))
      (swank--eval-forms-silently forms)
      (list (list :return (list :ok t) id)))
    (lambda (err ort) (swank--abort-mit-ort err ort id))))

;; swank:find-definitions-for-emacs (name) -> (:ok ((name location))) | (:ok (:error "...")).
;; M-. in SLIME. Map-Lookup zuerst; sonst REPL-Snippet-Fallback oder :error.
;; SLIME erwartet Liste von (dspec location)-Paaren, keine nackten Locations.
(defun swank:find-definitions-for-emacs (name id)
  (trap
    (let ((loc (swank--find-definition name)))
      (let ((location
              (if (null? loc)
                  (swank--location-or-error name)
                  (list :location
                        (list :file (car loc))
                        (list :line (cdr loc))
                        (list)))))
        (let ((result
                (if (swank--error-location? location)
                    location
                    (list (list name location)))))
          (list (list :return (list :ok result) id)))))
    (lambda (err)
      (list (list :return (list :abort (swank--fehler-text err)) id)))))

;; Test ob eine Location ein :error-Ergebnis ist (kein Sprung-Ziel).
(defun swank--error-location? (loc)
  (and (list? loc) (not (null? loc)) (equal? (car loc) :error)))

;; Kein Map-Treffer: REPL-definiert (Lambda/Macro) -> Snippet-Buffer;
;; Built-in (FUNC ohne Env) oder unbound -> :error.
(defun swank--location-or-error (name)
  (let ((kind (swank--definition-kind name)))
    (cond
      ((or (equal? kind "lambda") (equal? kind "macro"))
       (swank--snippet-location name kind (swank--definition-cell name)))
      ((equal? kind "builtin")
       (list :error
         (string-append "eingebaute Funktion '" name "' hat keine Quellposition")))
      (else
       (list :error (string-append "Symbol '" name "' nicht definiert"))))))

(defun swank--snippet-location (name kind cell)
  (let ((header (if (equal? kind "macro")
                    "(defmacro " "(defun ")))
    (let ((snippet (string-append header name " "
                    (swank--value-string (car cell)) " "
                    (swank--value-string (cdr cell)) ")")))
      (list :location
            (list :buffer (string-append "*slime-source " name "*")
                  (list :source snippet))
            (list :position 1)
            (list)))))

;; === Inspector ======================================================
;; Design 20261029: slime-inspect (C-c I) klappt Objekte auf, jeder Wert klickbar.
;; Zustand global im Env (--swank: ein Env pro Verbindung). Teil 0 ist
;; immer das Objekt selbst (= :id des Titels).

;; *inspectee*: aktuelles Objekt für inspector-eval. Nicht `*` wie in CL —
;; `*` ist die Multiplikation (Lisp-1).
(defvar *inspectee* ())
(defvar *swank--insp-parts* (make-hash-table))
(defvar *swank--insp-count* 0)
(defvar *swank--insp-content* ())
(defvar *swank--insp-back* ())
(defvar *swank--insp-fwd* ())
(defvar *swank--insp-limit* 500)

;; swank--insp-part: obj in die Teil-Tabelle, liefert seine Nummer.
(defun swank--insp-part (obj)
  (let ((n *swank--insp-count*))
    (puthash n *swank--insp-parts* obj)
    (set! *swank--insp-count* (+ n 1))
    n))

(defun swank--insp-value (obj)
  (list :value (swank--value-string obj) (swank--insp-part obj)))

(defun swank--insp-line (label obj)
  (list label (swank--insp-value obj) "\n"))

(defun swank--insp-lines (labels objs)
  (apply append (mapcar (lambda (p) (swank--insp-line (car p) (cadr p)))
                        (zip labels objs))))

(defun swank--insp-indexed (objs)
  (swank--insp-lines (mapcar (lambda (i) (format nil "  ~a: " i)) (iota (length objs)))
                     objs))

(defun swank--insp-slots (slots vals)
  (append (list (list :label "Slots:") "\n")
          (swank--insp-lines (mapcar (lambda (s) (format nil "  ~a = " s)) slots) vals)))

;; Einträge sortiert nach Druckform des Schlüssels — stabil bei `g`.
(defun swank--insp-hash (h)
  (let ((rows ()))
    (maphash (lambda (k v) (set! rows (cons (list (swank--value-string k) k v) rows))) h)
    (append (list (format nil "Einträge: ~a" (hash-table-count h)) "\n")
            (apply append
                   (mapcar (lambda (r)
                             (list "  " (swank--insp-value (cadr r)) " = "
                                   (swank--insp-value (caddr r)) "\n"))
                           (sort rows (lambda (a b) (string< (car a) (car b)))))))))

(defun swank--insp-symbol (s)
  (let* ((name (symbol-name s))
         (val  (trap (list (eval s)) (lambda (e) ())))
         (al   (swank--arglist name))
         (loc  (swank--find-definition name)))
    (append (if (null val) (list "Ungebunden" "\n") (swank--insp-line "Wert: " (car val)))
            (if (null al) () (list (string-append "Arglist: " al) "\n"))
            (if (null loc) () (list (format nil "Quelle: ~a:~a" (car loc) (cdr loc)) "\n")))))

;; Prüfreihenfolge wie Spec: Klasse vor Hashtabelle, Struct vor Liste.
(defun swank--insp-body (x)
  (let ((k (type-of x)))
    (cond ((assoc k *class-types*)
           (let ((slots (cadr (assoc k *class-types*))))
             (swank--insp-slots slots (mapcar (lambda (s) (gethash s x)) slots))))
          ((hash-table-p x) (swank--insp-hash x))
          ((assoc k *struct-types*)
           (swank--insp-slots (cadr (assoc k *struct-types*)) (cdr x)))
          ((eq k 'vector)
           (swank--insp-indexed (mapcar (lambda (i) (aref x i)) (iota (length x)))))
          ((and (pair? x) (>= (%proper-length x) 0)) (swank--insp-indexed x))
          ((pair? x)
           (append (swank--insp-line "  car: " (car x)) (swank--insp-line "  cdr: " (cdr x))))
          ((and (symbol? x) (not (null x))) (swank--insp-symbol x))
          (t (list (string-append "Wert: " (swank--value-string x)) "\n")))))

(defun swank--insp-range (from to)
  (let* ((len (length *swank--insp-content*))
         (end (min to len)))
    (list (take (- end from) (drop from *swank--insp-content*)) len from end)))

;; swank--insp-open: x rendern und zum aktuellen Objekt machen.
(defun swank--insp-open (x)
  (clrhash *swank--insp-parts*)
  (set! *swank--insp-count* 0)
  (set! *inspectee* x)
  (let ((id (swank--insp-part x)))
    (set! *swank--insp-content*
          (append (swank--insp-line "Typ: " (type-of x)) (swank--insp-body x)))
    (list :title (swank--value-string x) :id id
          :content (swank--insp-range 0 *swank--insp-limit*))))

(defun swank:init-inspector (string id)
  (trap
    (let ((x (swank--eval1 (car (swank--read-all string)))))
      (set! *swank--insp-back* ())
      (set! *swank--insp-fwd* ())
      (list (list :return (list :ok (swank--insp-open x)) id)))
    (lambda (err)
      (list (list :return (list :abort (swank--fehler-text err)) id)))))

(defun swank:inspect-nth-part (n id)
  (let ((hit (multiple-value-list (gethash n *swank--insp-parts*))))
    (if (null (cadr hit))
        (list (list :return (list :abort (format nil "inspect-nth-part: kein Teil ~a" n)) id))
        (begin
          (set! *swank--insp-back* (cons *inspectee* *swank--insp-back*))
          (set! *swank--insp-fwd* ())
          (list (list :return (list :ok (swank--insp-open (car hit))) id))))))

(defun swank:inspector-pop (id)
  (if (null *swank--insp-back*)
      (list (list :return (list :ok ()) id))
      (let ((x (car *swank--insp-back*)))
        (set! *swank--insp-back* (cdr *swank--insp-back*))
        (set! *swank--insp-fwd* (cons *inspectee* *swank--insp-fwd*))
        (list (list :return (list :ok (swank--insp-open x)) id)))))

(defun swank:inspector-next (id)
  (if (null *swank--insp-fwd*)
      (list (list :return (list :ok ()) id))
      (let ((x (car *swank--insp-fwd*)))
        (set! *swank--insp-fwd* (cdr *swank--insp-fwd*))
        (set! *swank--insp-back* (cons *inspectee* *swank--insp-back*))
        (list (list :return (list :ok (swank--insp-open x)) id)))))

(defun swank:inspector-reinspect (id)
  (list (list :return (list :ok (swank--insp-open *inspectee*)) id)))

(defun swank:quit-inspector (id)
  (clrhash *swank--insp-parts*)
  (set! *swank--insp-count* 0)
  (set! *inspectee* ())
  (set! *swank--insp-content* ())
  (set! *swank--insp-back* ())
  (set! *swank--insp-fwd* ())
  (list (list :return (list :ok ()) id)))

(defun swank:inspector-range (from to id)
  (list (list :return (list :ok (swank--insp-range from to)) id)))

(defun swank--insp-eval-all (forms last)
  (if (null forms)
      last
      (swank--insp-eval-all (cdr forms) (swank--eval1 (car forms)))))

;; inspector-eval: Formen im Root-Env, *inspectee* = aktuelles Objekt.
;; Buffer aktualisiert sich nicht selbst (wie SBCL) — `g` in Emacs.
(defun swank:inspector-eval (string id)
  (trap
    (let ((result (swank--insp-eval-all (swank--read-all string) ())))
      (list (list :return (list :ok (swank--value-string result)) id)))
    (lambda (err)
      (list (list :return (list :abort (swank--fehler-text err)) id)))))

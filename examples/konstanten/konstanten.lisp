;; ********************************************************************
;; examples/konstanten/konstanten.lisp — Mathematische Konstanten
;; Autor    : Gerhard Quell - gquell@skequell.de
;; CoAutor  : claude-opus-5-5
;; Copyright: 2026 Gerhard Quell - SKEQuell
;; Erstellt : 20261204
;; ********************************************************************
;; Quelle: Gerhards Notizliste docs/const.lisp (unverändert).
;;
;; 1. Jede Konstante als Float64 (≈ 16 gültige Stellen):
;;      *pi*  *goldener-schnitt*  *catalan*  …
;; 2. Hochgenau über Maxima (String, Stellen abgeschnitten, nicht gerundet):
;;      (konstante '*pi* 50)  → "3.1415926535897932384626433832795028841971693993751"
;;    Nur für Konstanten in *konstanten-formeln*; alle anderen → Fehler.
;;
;; golisp2 kennt kein defconstant → defparameter (Docstring wird
;; akzeptiert und ignoriert, siehe docs/lisp-semantik.md).
;; ********************************************************************

;; === Algebraische und klassische Konstanten ==========================

(defparameter *pi* 3.14159265358979323846 "Kreiszahl π")
(defparameter *e* 2.71828182845904523536 "Eulersche Zahl e")
(defparameter *wurzel-2* 1.41421356237309504880 "Quadratwurzel aus 2")
(defparameter *wurzel-3* 1.73205080756887729352 "Quadratwurzel aus 3")
(defparameter *euler-mascheroni* 0.57721566490153286060 "Euler-Mascheroni-Konstante γ")
;; Notiz: „1,618…“ (Komma statt Punkt) — Ziffern stimmen.
(defparameter *goldener-schnitt* 1.61803398874989484820 "Goldener Schnitt φ")
(defparameter *lemniskate* 2.62205755429211981046 "Lemniskatische Konstante ϖ")
(defparameter *catalan* 0.91596559417721901505 "Catalansche Konstante G")
(defparameter *apery* 1.20205690315959428539 "Apéry-Konstante ζ(3), irrational")
(defparameter *glaisher-kinkelin* 1.28242712910062263687 "Glaisher-Kinkelin-Konstante A")
(defparameter *gieseking* 1.0149416064096536250 "Gieseking-Konstante G")
(defparameter *lieb-eis* 1.53960071783900203869 "Liebs Eiswürfelkonstante (8/9·√3)")

;; === Dynamische Systeme ==============================================

(defparameter *feigenbaum-delta* 4.66920160910299067185 "1. Feigenbaum-Konstante δ")
(defparameter *feigenbaum-alpha* 2.50290787509589282228 "2. Feigenbaum-Konstante α")
;; Näherung (Notiz: ≈)
(defparameter *embree-trefethen* 0.70258 "Embree-Trefethen-Konstante β*")
;; Näherung (Notiz: ≈)
(defparameter *viswanath* 1.13198824 "Viswanath-Konstante K")

;; === Zahlentheorie ===================================================

(defparameter *primzahlzwillinge* 0.66016181584686957392 "Primzahlzwillingskonstante C2")
(defparameter *meissel-mertens* 0.26149721284764278375 "Meissel-Mertens-Konstante M1")
;; Näherung (Notiz: ≈)
(defparameter *brun-zwillinge* 1.902160583104 "Brunsche Konstante für Primzahlzwillinge B2")
;; Näherung (Notiz: ≈)
(defparameter *brun-vierlinge* 0.8705883800 "Brunsche Konstante für Primzahlvierlinge B4")
(defparameter *landau-ramanujan* 0.76422365358922066299 "Landau-Ramanujan-Konstante K")
;; Näherung (Notiz: ≈). Legendres historische Schätzung; der heute
;; bewiesene Grenzwert (Primzahlsatz) ist genau 1.
(defparameter *legendre* 1.08366 "Legendre-Konstante B (historisch)")
(defparameter *ramanujan-soldner* 1.45136923488338105028 "Ramanujan-Soldner-Konstante μ")
(defparameter *erdoes-borwein* 1.60669515241529176378 "Erdős-Borwein-Konstante E")
(defparameter *bernstein* 0.28016949902386913303 "Bernstein-Konstante β")
(defparameter *gauss-kuzmin-wirsing* 0.30366300289873265859 "Gauß-Kuzmin-Wirsing-Konstante λ")
;; Näherung (Notiz: ≈)
(defparameter *hafner-sarnak-mccurley* 0.3532363719 "Hafner-Sarnak-McCurley-Konstante D(1)")
(defparameter *golomb-dickman* 0.62432998854355087099 "Golomb-Dickman-Konstante λ, μ")
(defparameter *cahen* 0.64341054628833802618 "Cahen-Konstante")
(defparameter *laplace-grenzwert* 0.66274341934918158097 "Grenzwert von Laplace")
(defparameter *alladi-grinstead* 0.80939402054063913071 "Alladi-Grinstead-Konstante")
;; Näherung (Notiz: ≈)
(defparameter *lengyel* 1.09868580552518701 "Lengyel-Konstante Λ")
(defparameter *chintschin-levy* 1.18656911041562545282 "Chintschin-Lévy-Konstante")
;; Setzt die Riemannsche Vermutung voraus.
(defparameter *mills* 1.30637788386308069046 "Mills-Konstante θ")
(defparameter *backhouse* 1.45607494858268967139 "Backhouse-Konstante")
(defparameter *porter* 1.46707807943397547289 "Porter-Konstante")
(defparameter *niven* 1.70521114010536776428 "Niven-Konstante")
(defparameter *sierpinski* 2.58498175957925321706 "Sierpiński-Konstante")
(defparameter *chintschin* 2.68545200106530644530 "Chintschin-Konstante")
(defparameter *fransen-robinson* 2.80777024202851936522 "Fransén-Robinson-Konstante F")
;; Näherung (Notiz: ≈); hängt von der gewählten universellen Maschine ab.
(defparameter *chaitin* 0.0078749969978123844 "Chaitinsche Konstante Ω")

;; de-Bruijn-Newman-Konstante Λ: bewusst KEIN Wert — die Notiz kennt nur
;; die (veraltete) Schranke Λ > −2.7×10⁻⁹. Bekannt ist heute 0 ≤ Λ ≤ 0.2
;; (Rodgers–Tao 2020 / Platt–Trudgian 2021); einen Zahlenwert gibt es nicht.

;; === Hochgenau über Maxima ===========================================

;; Name → Maxima-Ausdruck. Jede Formel live gegen die Notiz geprüft.
;; Reihen laufen bis 4*fpprec+20: Glieder fallen mindestens wie 2^-n.
(defparameter *konstanten-formeln*
  '((*pi* . "%pi")
    (*e* . "%e")
    (*wurzel-2* . "sqrt(2)")
    (*wurzel-3* . "sqrt(3)")
    (*euler-mascheroni* . "%gamma")
    (*goldener-schnitt* . "%phi")
    (*lemniskate* . "gamma(1/4)^2/(2*sqrt(2*%pi))")
    (*catalan* . "(psi[1](1/4) - %pi^2)/8")
    (*apery* . "zeta(3)")
    (*gieseking* . "(9 - psi[1](2/3) + psi[1](4/3))/(4*sqrt(3))")
    (*lieb-eis* . "8*sqrt(3)/9")
    (*chintschin-levy* . "%pi^2/(12*log(2))")
    (*sierpinski* . "%pi*(2*log(2) + 3*log(%pi) + 2*%gamma - 4*log(gamma(1/4)))")
    (*erdoes-borwein* . "sum(1/(2^n - 1), n, 1, 4*fpprec + 20)")
    (*niven* . "1 + sum(1 - 1/zeta(j), j, 2, 4*fpprec + 20)")
    (*alladi-grinstead* . "exp(sum((zeta(k+1) - 1)/k, k, 1, 4*fpprec + 20) - 1)")
    (*ramanujan-soldner* . "bf_find_root(expintegral_ei(log(x)), x, 1.4b0, 1.5b0)")
    (*laplace-grenzwert* . "bf_find_root(x*exp(sqrt(1+x^2))/(1+sqrt(1+x^2)) - 1, x, 0.6b0, 0.7b0)")))

;; Lazy geöffnete Session, wiederverwendet. defvar: Reload behält sie.
(defvar *konstanten-maxima* '())

(defun %konstanten-session ()
  (unless *konstanten-maxima*
    (set! *konstanten-maxima* (maxima-open)))
  *konstanten-maxima*)

;; "9.159…b-1" → "0.9159…" mit genau stellen gültigen Ziffern (abgeschnitten).
(defun %bfloat->dezimal (bf stellen name)
  (let* ((teile (string-split bf "b"))
         (mantisse (string-split (car teile) ".")))
    (unless (and (= (length teile) 2)
                 (= (length mantisse) 2)
                 (= (string-length (car mantisse)) 1)
                 (>= (string-length (cadr mantisse)) stellen))
      (error (format nil "konstante: Maxima-Antwort für ~a unbrauchbar: ~a" name bf)))
    (let* ((exponent (parse-int (cadr teile)))
           (ziffern (substring (apply string-append mantisse) 0 stellen)))
      (cond ((< exponent 0)
             (string-append "0."
                            (apply string-append
                                   (make-list (- (- exponent) 1) :initial-element "0"))
                            ziffern))
            ;; shortcut: Ergebnisse >= 10^stellen werden nicht mit Nullen aufgefüllt
            ((>= (+ exponent 1) stellen) ziffern)
            (t (string-append (substring ziffern 0 (+ exponent 1)) "."
                              (substring ziffern (+ exponent 1) stellen)))))))

;; (konstante '*catalan* 40) → String mit 40 gültigen Stellen.
(defun konstante (name &optional (stellen 30))
  (unless (and (integerp stellen) (> stellen 0))
    (error (format nil "konstante: stellen muss eine positive Ganzzahl sein, nicht ~a" stellen)))
  (let ((formel (assoc name *konstanten-formeln*)))
    (unless formel
      (error (format nil "konstante: keine Maxima-Formel für ~a (nur Float-Wert vorhanden oder unbekannt)" name)))
    ;; 10 Schutzstellen, danach abschneiden: alle gelieferten Ziffern sind gültig.
    (%bfloat->dezimal
     (maxima-eval (%konstanten-session)
                  (format nil "fpprec:~a$ bfloat(~a)" (+ stellen 10) (cdr formel))
                  120)
     stellen name)))

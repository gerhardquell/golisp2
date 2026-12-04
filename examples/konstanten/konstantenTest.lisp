;; ********************************************************************
;; examples/konstanten/konstantenTest.lisp — Tests für konstanten.lisp
;; Autor    : Gerhard Quell - gquell@skequell.de
;; CoAutor  : claude-opus-5-5
;; Copyright: 2026 Gerhard Quell - SKEQuell
;; Erstellt : 20261204
;; ********************************************************************
;; Aufruf aus dem Repo-Wurzelverzeichnis:
;;   golisp2 examples/konstanten/konstantenTest.lisp
;; Maxima-Tests werden übersprungen, wenn maxima nicht startet.
;; ********************************************************************

(load "tests/test-framework.lisp")
(load "examples/konstanten/konstanten.lisp")

(defsuite 'konstanten)

(defun %fehler? (thunk)
  (handler-case (begin (funcall thunk) '()) (error (c) t)))

(deftest floats :suite 'konstanten
  (is (= *pi* 3.141592653589793))
  (is (= *goldener-schnitt* 1.618033988749895))
  (is (= *catalan* 0.915965594177219))
  (is (= *feigenbaum-delta* 4.66920160910299))
  (is (< (abs (- *wurzel-2* (sqrt 2))) 1e-15)))

(deftest ohne-formel-fehler :suite 'konstanten
  (is (%fehler? (lambda () (konstante '*gibt-es-nicht*))))
  (is (%fehler? (lambda () (konstante '*feigenbaum-delta*))))
  (is (%fehler? (lambda () (konstante '*pi* 0)))))

(if (ignore-errors (maxima-close (maxima-open)))
    (deftest maxima :suite 'konstanten
      (is (equal? "3.14159265358979323846264338"
                  (substring (konstante '*pi* 30) 0 28)))
      (is (= 30 (- (string-length (konstante '*pi* 30)) 1)))
      (is (equal? "0.915965594177219015054603514932"
                  (konstante '*catalan* 30)))
      (is (equal? "2.622057554292119810464839589"
                  (konstante '*lemniskate* 28))))
    (println "SKIP: maxima nicht verfügbar — Maxima-Tests übersprungen"))

(exit (run-tests))

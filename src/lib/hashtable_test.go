//**********************************************************************
//  lib/hashtable_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : kimi-k3
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260723
//**********************************************************************
// Hashtables: gethash-MV-Vertrag, Testmodi (eql/equal), Mutation,
// maphash. evalEq nutzt nur BaseEnv — die Primitive brauchen keine
// Stdlib. setf-gethash wird in der Konformitäts-Suite abgedeckt
// (dort lädt die Stdlib).
//**********************************************************************

package lib

import "testing"

func TestHashTableBasis(t *testing.T) {
  evalEq(t, `(hash-table-p (make-hash-table))`, "t")
  evalEq(t, `(hash-table-p 'x)`, "()")
  evalEq(t, `(hash-table-count (make-hash-table))`, "0")
  // gethash liefert MV: Wert + gefunden?; Nicht-MV-Kontext sieht Primärwert
  evalEq(t, `(gethash 'a (make-hash-table))`, "()")
  evalEq(t, `(multiple-value-list (gethash 'a (make-hash-table)))`, "(() ())")
  evalEq(t, `(gethash 'a (make-hash-table) 'def)`, "def")
  evalEq(t, `(multiple-value-list (gethash 'a (make-hash-table) 'def))`, "(def ())")
}

func TestHashTableMutation(t *testing.T) {
  evalEq(t, `
    (let ((h (make-hash-table)))
      (puthash 'a h 1)
      (puthash 'b h 2)
      (list (gethash 'a h) (gethash 'b h) (hash-table-count h)))`, "(1 2 2)")
  // Überschreiben zählt nicht doppelt
  evalEq(t, `
    (let ((h (make-hash-table)))
      (puthash 'a h 1)
      (puthash 'a h 9)
      (list (gethash 'a h) (hash-table-count h)))`, "(9 1)")
  // remhash: t bei Treffer, nil bei Fehlschlag (CL)
  evalEq(t, `
    (let ((h (make-hash-table)))
      (puthash 'a h 1)
      (list (remhash 'a h) (remhash 'a h) (hash-table-count h)))`, "(t () 0)")
  // clrhash liefert die (leere) Tabelle
  evalEq(t, `
    (let ((h (make-hash-table)))
      (puthash 'a h 1)
      (clrhash h)
      (hash-table-count h))`, "0")
}

func TestHashTableTestModi(t *testing.T) {
  // eql (default): Zahlen nach Wert, Symbole nach Name
  evalEq(t, `
    (let ((h (make-hash-table)))
      (puthash 7 h 'sieben)
      (puthash 'k h 'ka)
      (list (gethash 7 h) (gethash 'k h)))`, "(sieben ka)")
  // equal: Strings und Listen strukturell
  evalEq(t, `
    (let ((h (make-hash-table :test 'equal)))
      (puthash "s" h 5)
      (puthash '(1 2) h 7)
      (list (gethash "s" h) (gethash (list 1 2) h)))`, "(5 7)")
  // eq ist Alias für eql-Keying
  evalEq(t, `
    (let ((h (make-hash-table :test 'eq)))
      (puthash 'k h 9)
      (gethash 'k h))`, "9")
  // nil ist ein gültiger Schlüssel
  evalEq(t, `
    (let ((h (make-hash-table)))
      (puthash () h 'leer)
      (gethash () h))`, "leer")
}

func TestHashTableMaphash(t *testing.T) {
  evalEq(t, `
    (let ((h (make-hash-table)) (sum 0))
      (puthash 'x h 10)
      (puthash 'y h 20)
      (maphash (lambda (k v) (set! sum (+ sum v))) h)
      sum)`, "30")
  // maphash liefert nil
  evalEq(t, `(maphash (lambda (k v) k) (make-hash-table))`, "()")
  // Callback darf die Tabelle modifizieren (Snapshot-Iteration)
  evalEq(t, `
    (let ((h (make-hash-table)))
      (puthash 'x h 1)
      (maphash (lambda (k v) (remhash k h)) h)
      (hash-table-count h))`, "0")
}

func TestHashTableFehler(t *testing.T) {
  evalErr(t, `(gethash 'a 'keine-tabelle)`)
  evalErr(t, `(puthash 'a 'keine-tabelle 1)`)
  evalErr(t, `(make-hash-table :test 'equalp)`)
  evalErr(t, `(maphash 'keine-fn (let ((h (make-hash-table))) (puthash 'a h 1) h))`)
}

// equal-Tabellen: mutable Objekte (Tabellen, Vektoren, Funktionen) sind
// Schlüssel nach Identität wie in CL — auch eingebettet in Listen. Früher
// kollidierten sie über ihre Druckform (#<hash-table>).
func TestHashTableEqualIdentitaetsSchluessel(t *testing.T) {
  evalEq(t, `
    (let ((h (make-hash-table :test 'equal))
          (o1 (make-hash-table)) (o2 (make-hash-table)))
      (puthash o1 h 'eins)
      (puthash o2 h 'zwei)
      (list (gethash o1 h) (gethash o2 h) (hash-table-count h)))`, "(eins zwei 2)")
  evalEq(t, `
    (let ((h (make-hash-table :test 'equal))
          (o1 (make-hash-table)) (o2 (make-hash-table)))
      (puthash (list 'k o1) h 'L1)
      (list (gethash (list 'k o1) h) (gethash (list 'k o2) h)))`, "(L1 ())")
  evalEq(t, `
    (let ((h (make-hash-table :test 'equal)))
      (puthash (lambda (x) x) h 1)
      (puthash (lambda (x) x) h 2)
      (hash-table-count h))`, "2")
  // Punktpaar bleibt vom Listenende unterscheidbar
  evalEq(t, `
    (let ((h (make-hash-table :test 'equal)))
      (puthash (cons 1 2) h 'paar)
      (list (gethash (cons 1 2) h) (gethash (list 1 2) h)))`, "(paar ())")
}

// Druckform: Objekte mit :class-Symbol zeigen die Klasse, sonst #<hash-table>.
func TestHashTableDruckformKlasse(t *testing.T) {
  evalEq(t, `(let ((h (make-hash-table))) (puthash :class h 'schiff) (format nil "~a" h))`, `"#<schiff>"`)
  evalEq(t, `(format nil "~a" (make-hash-table))`, `"#<hash-table>"`)
  evalEq(t, `(let ((h (make-hash-table))) (puthash :class h "text") (format nil "~a" h))`, `"#<hash-table>"`)
}

// equal-Schlüssel: String-/Symbolinhalt darf nicht als Listenstruktur
// gelesen werden ("a s:b" ≠ "a" "b").
func TestHashTableEqualSchluesselEindeutig(t *testing.T) {
  evalEq(t, `
    (let ((h (make-hash-table :test 'equal)))
      (puthash (list "a s:b") h 'eins)
      (list (gethash (list "a" "b") h) (hash-table-count h)))`, "(() 1)")
  evalEq(t, `
    (let ((h (make-hash-table :test 'equal)))
      (puthash (list "x )") h 1)
      (puthash (list "x" ")") h 2)
      (hash-table-count h))`, "2")
}

// eql/eq-Tabellen: Strings nach Identität wie CL — ein frisch erzeugter
// String gleichen Inhalts ist ein anderer Schlüssel. equal vergleicht
// Strings weiter nach Inhalt; Zahlen und Symbole bleiben unverändert.
func TestHashTableEqlStringIdentitaet(t *testing.T) {
  evalEq(t, `
    (let ((h (make-hash-table)))
      (puthash "a" h 1)
      (gethash (format nil "~a" "a") h))`, "()")
  evalEq(t, `
    (let ((h (make-hash-table :test 'eq)))
      (puthash "a" h 1)
      (multiple-value-list (gethash (format nil "~a" "a") h)))`, "(() ())")
  // dasselbe String-Objekt findet sich
  evalEq(t, `
    (let ((h (make-hash-table)) (s (format nil "~a" "a")))
      (puthash s h 1)
      (puthash s h 2)
      (list (gethash s h) (hash-table-count h)))`, "(2 1)")
  // zwei gleiche Strings sind zwei Schlüssel
  evalEq(t, `
    (let ((h (make-hash-table)))
      (puthash (format nil "~a" "a") h 1)
      (puthash (format nil "~a" "a") h 2)
      (hash-table-count h))`, "2")
  // equal: frischer String findet, auch in Listen
  evalEq(t, `
    (let ((h (make-hash-table :test 'equal)))
      (puthash "a" h 1)
      (puthash (list "x" 1) h 2)
      (list (gethash (format nil "~a" "a") h)
            (gethash (list (format nil "~a" "x") 1) h)))`, "(1 2)")
  // Zahlen nach Wert und Zahlart, Symbole nach Name
  evalEq(t, `
    (let ((h (make-hash-table)))
      (puthash 1 h 'eins)
      (puthash 'k h 'ka)
      (list (gethash (+ 0 1) h) (gethash 1.0 h) (gethash (intern "k") h)))`, "(eins () ka)")
}

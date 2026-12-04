;; 10-zeichen.lisp — Zeichen-Typ (0.43.0): Reader, Drucker, Vergleich,
;; Primitive, ~c, string-Designator. Nur ASCII (clisp druckt Nicht-ASCII mit
;; Unicode-Namen); eq, type-of und code-char-Surrogate bewusst nicht hier
;; (CL lässt eq offen, clisp: standard-char, Surrogate sind clisp-Zeichen).
#\a
#\Space
#\space
#\Newline
#\Tab
#\(
(list #\a #\b)
(characterp #\a)
(characterp "a")
(char "abc" 1)
(char "abc" 3)
(char-code #\a)
(code-char 97)
(code-char 32)
(eql #\a #\a)
(eql #\a #\b)
(eql #\a "a")
(= #\a #\a)
(char= #\a #\a #\a)
(char= #\a #\a #\b)
(char< #\a #\b #\c)
(char< #\a #\c #\b)
(char< #\a #\a)
(char= #\a "a")
(char-upcase #\a)
(char-downcase #\Q)
(char-upcase #\1)
(alpha-char-p #\a)
(alpha-char-p #\1)
(digit-char-p #\7)
(digit-char-p #\a)
(digit-char-p #\a 16)
(digit-char-p #\8 8)
(string #\a)
(string "ab")
(format nil "~a" #\a)
(format nil "~s" #\a)
(format nil "~c" #\a)
(format nil "~s" #\Space)
(format nil "~@c" #\a)
(format nil "~c" "a")
(format nil "~c" 65)
(coerce "ab" 'list)
(coerce (list #\a #\b) 'string)
(member #\b (list #\a #\b #\c))
(position #\c (list #\a #\b #\c))
(let ((h (make-hash-table))) (setf (gethash #\a h) 1) (gethash (char "a" 0) h))

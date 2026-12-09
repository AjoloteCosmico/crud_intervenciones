package auth

import (
	"bufio"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

func CreateInitialAdmin(db *sql.DB) error {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Nombre del administrador: ")
	name, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 150 {
		return errors.New("nombre inválido")
	}

	fmt.Print("Correo electrónico: ")
	email, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") || len(email) > 254 {
		return errors.New("correo electrónico inválido")
	}

	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("el comando debe ejecutarse en una terminal interactiva")
	}
	fmt.Print("Contraseña (mínimo 12 caracteres): ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return err
	}
	fmt.Print("Confirma la contraseña: ")
	confirmation, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return err
	}
	if string(password) != string(confirmation) {
		return errors.New("las contraseñas no coinciden")
	}
	hash, err := HashPassword(string(password))
	if err != nil {
		return err
	}

	var id int64
	err = db.QueryRow(`
INSERT INTO usuario (nombre, email, password_hash, id_rol)
SELECT $1, $2, $3, id_rol FROM rol
WHERE clave = 'administrador' AND activo = TRUE
RETURNING id_usuario`, name, email, hash).Scan(&id)
	if err != nil {
		return fmt.Errorf("crear administrador (verifica que el correo no esté registrado y exista el rol administrador): %w", err)
	}
	fmt.Printf("Administrador creado. ID de usuario: %d\n", id)
	return nil
}

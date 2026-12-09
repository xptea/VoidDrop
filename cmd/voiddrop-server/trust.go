package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/xptea/voiddrop/internal/receiver"
)

// allow lets a device, or every device of a login, send (or, with allow
// false, blocks a device). A running serve picks it up.
func allow(args []string, yes bool) error {
	verb := map[bool]string{true: "allow", false: "block"}[yes]
	if len(args) != 1 {
		return fmt.Errorf("%s takes one device or login: voiddrop %s DEVICE", verb, verb)
	}
	c, err := loadConfig()
	if err != nil {
		return err
	}
	who := args[0]
	if strings.Contains(who, "@") {
		if !yes {
			return errors.New("block one device at a time, by its name")
		}
		if !c.isOwner(who) {
			c.Owners = append(c.Owners, who)
		}
		if err := c.save(); err != nil {
			return err
		}
		fmt.Printf("All of %s's devices may send now, as yours do.\n", who)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, nodes, err := tailnetNow(ctx)
	if err != nil {
		return err
	}
	n, err := findDevice(nodes, who)
	if err != nil {
		return err
	}
	c.Devices = slices.DeleteFunc(c.Devices, func(k receiver.Known) bool { return k.ID == n.ID })
	c.Devices = append(c.Devices, receiver.Known{ID: n.ID, Name: n.Name, Login: n.OwnerLogin, Allowed: yes})
	if err := c.save(); err != nil {
		return err
	}
	if yes {
		fmt.Printf("%s may send now.\n", n.Name)
	} else {
		fmt.Printf("%s is blocked.\n", n.Name)
	}
	return nil
}

// forget drops what allow or block said of a device or login.
func forget(args []string) error {
	if len(args) != 1 {
		return errors.New("forget takes one device or login")
	}
	c, err := loadConfig()
	if err != nil {
		return err
	}
	who := lower(args[0])
	before := len(c.Owners) + len(c.Devices)
	c.Owners = slices.DeleteFunc(c.Owners, func(o string) bool { return lower(o) == who })
	c.Devices = slices.DeleteFunc(c.Devices, func(k receiver.Known) bool { return lower(k.Name) == who || k.ID == args[0] })
	if len(c.Owners)+len(c.Devices) == before {
		return fmt.Errorf("nothing was said of %q (voiddrop allowed lists it all)", args[0])
	}
	if err := c.save(); err != nil {
		return err
	}
	fmt.Printf("Forgot %s.\n", args[0])
	return nil
}

// allowed lists the owners and the devices allowed or blocked.
func allowed(args []string) error {
	if len(args) > 0 {
		return errors.New("allowed takes no arguments")
	}
	c, err := loadConfig()
	if err != nil {
		return err
	}
	if len(c.Owners)+len(c.Devices) == 0 {
		fmt.Println("Only devices of this server's own Tailscale account may send.")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "WHO\tLOGIN\t")
	for _, o := range c.Owners {
		fmt.Fprintf(w, "all devices\t%s\tallowed, as yours\n", o)
	}
	for _, k := range c.Devices {
		state := "allowed"
		if !k.Allowed {
			state = "blocked"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", k.Name, k.Login, state)
	}
	return w.Flush()
}

// SPDX-FileCopyrightText: 2023 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//go:build tinygo
// +build tinygo

// Package mdns implements mDNS (multicast DNS)
// This is a TinyGo stub - mDNS is not supported.
package mdns

import (
	"context"
	"errors"
	"net"
	"net/netip"

	"github.com/pion/logging"
	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

// DefaultAddressIPv4 is the default mDNS IPv4 multicast address
const DefaultAddressIPv4 = "224.0.0.251:5353"

// DefaultAddressIPv6 is the default mDNS IPv6 multicast address
const DefaultAddressIPv6 = "[FF02::FB]:5353"

var errNotSupported = errors.New("mDNS not supported in TinyGo")

// Config is used to configure an mDNS server
type Config struct {
	QueryInterval   interface{}
	LocalNames      []string
	LocalAddress    net.IP
	LoggerFactory   logging.LoggerFactory
	IncludeLoopback bool
	Net             interface{}
	Interfaces      []net.Interface
}

// Conn represents an mDNS Server
type Conn struct{}

// Server creates a new mDNS Server (stub for TinyGo)
func Server(multicastPktConnV4 *ipv4.PacketConn, multicastPktConnV6 *ipv6.PacketConn, config *Config) (*Conn, error) {
	return nil, errNotSupported
}

// Query sends an mDNS query (stub for TinyGo)
// Deprecated: Use QueryAddr instead
func (c *Conn) Query(ctx context.Context, name string) (net.IP, error) {
	return nil, errNotSupported
}

// QueryAddr sends mDNS Queries for the following name (stub for TinyGo)
func (c *Conn) QueryAddr(ctx context.Context, name string) (dnsmessage.ResourceHeader, netip.Addr, error) {
	return dnsmessage.ResourceHeader{}, netip.Addr{}, errNotSupported
}

// Close closes the mDNS server (stub for TinyGo)
func (c *Conn) Close() error {
	return nil
}

package middleware

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// TrustedProxyRealIP extrai o IP real do cliente a partir de X-Forwarded-For / X-Real-IP
// exclusivamente quando o peer imediato (r.RemoteAddr) pertence a um IP ou CIDR confiável.
// Quando trustedProxies está vazio, nenhum cabeçalho encaminhado é confiado (proteção contra spoofing).
func TrustedProxyRealIP(trustedProxies []string) func(http.Handler) http.Handler {
	prefixes := parseTrustedPrefixes(trustedProxies)
	if len(prefixes) == 0 {
		return func(next http.Handler) http.Handler {
			return next
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			peerIP, ok := parseAddrFromRemoteAddr(r.RemoteAddr)
			if !ok || !isTrustedIP(peerIP, prefixes) {
				next.ServeHTTP(w, r)
				return
			}

			if clientIP, found := extractClientIP(r, prefixes); found {
				r.RemoteAddr = clientIP.Unmap().String()
			}

			next.ServeHTTP(w, r)
		})
	}
}

func parseTrustedPrefixes(entries []string) []netip.Prefix {
	prefixes := make([]netip.Prefix, 0, len(entries))
	for _, raw := range entries {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			continue
		}
		if strings.Contains(entry, "/") {
			if p, err := netip.ParsePrefix(entry); err == nil {
				prefixes = append(prefixes, p.Masked())
			}
			continue
		}
		if ip, err := netip.ParseAddr(entry); err == nil {
			ip = ip.Unmap()
			prefixes = append(prefixes, netip.PrefixFrom(ip, ip.BitLen()))
		}
	}
	return prefixes
}

func parseAddrFromRemoteAddr(remoteAddr string) (netip.Addr, bool) {
	host := strings.TrimSpace(remoteAddr)
	if host == "" {
		return netip.Addr{}, false
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	return ip.Unmap(), true
}

func isTrustedIP(ip netip.Addr, prefixes []netip.Prefix) bool {
	ip = ip.Unmap()
	for _, prefix := range prefixes {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}

func extractClientIP(r *http.Request, trusted []netip.Prefix) (netip.Addr, bool) {
	if xffValues := r.Header.Values("X-Forwarded-For"); len(xffValues) > 0 {
		rawHops := strings.Split(strings.Join(xffValues, ","), ",")
		var fallback netip.Addr
		var hasFallback bool

		// Caminha da direita para a esquerda descartando proxies confiáveis para impedir
		// que chamadores injetem valores falsos no início do cabeçalho X-Forwarded-For.
		for i := len(rawHops) - 1; i >= 0; i-- {
			candidate := strings.TrimSpace(rawHops[i])
			if candidate == "" {
				continue
			}
			ip, err := netip.ParseAddr(candidate)
			if err != nil {
				continue
			}
			ip = ip.Unmap()
			if !isTrustedIP(ip, trusted) {
				return ip, true
			}
			fallback = ip
			hasFallback = true
		}

		if hasFallback {
			return fallback, true
		}
	}

	if xRealIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); xRealIP != "" {
		if ip, err := netip.ParseAddr(xRealIP); err == nil {
			return ip.Unmap(), true
		}
	}

	return netip.Addr{}, false
}

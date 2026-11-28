/* Inert stand-in for a "malicious" preloaded library: it contains no code.
 * Build: gcc -shared -nostdlib -fPIC -Wl,--build-id=none,-z,norelro -s -o noop.so noop.c */

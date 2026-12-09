/* Inert stand-in for a "renamed hacking tool": it exits immediately with code 0.
 * No CRT, no network, no files; the only import is kernel32!ExitProcess.
 * Build: gcc -nostdlib -nostartfiles -Os -s -Wl,--entry=start,--file-alignment=512,--build-id=none,--no-insert-timestamp -o noop.exe noop.exe.c -lkernel32 */
__declspec(dllimport) void __stdcall ExitProcess(unsigned);
void start(void) { ExitProcess(0); }

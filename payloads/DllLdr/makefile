CCX64	= x86_64-w64-mingw32-gcc
CCX86	= i686-w64-mingw32-gcc

COMMON  = ../ReflectiveLoaderKit/Common
INCLUDE = -I Include -I $(COMMON)
OPTIONS = -w -Wall -Wextra -masm=intel -fPIC -fno-asynchronous-unwind-tables
OPTIONS += -Wno-incompatible-pointer-types -Wno-int-conversion
OPTIONS += $(INCLUDE)

EXECUTABLE_X64 = DllLdr.x64.o
RAWBINARY_X64  = ../DllLdr.x64.bin

ENTRY_O    = Source/Entry.o
MAPPER_O   = $(COMMON)/MugenReflectiveMap.o
UTIL_O     = $(COMMON)/MapperUtil.o
RESOLVE_O  = $(COMMON)/MugenApiResolve.o

all: x64

x64: clean
	@ echo "[*] Compile inject loader objects (Mugen Common + Entry)..."
	@ $(CCX64) -c Source/Entry.c -o $(ENTRY_O) $(OPTIONS)
	@ $(CCX64) -c $(COMMON)/MugenReflectiveMap.c -o $(MAPPER_O) $(OPTIONS)
	@ $(CCX64) -c $(COMMON)/MapperUtil.c -o $(UTIL_O) $(OPTIONS)
	@ $(CCX64) -c $(COMMON)/MugenApiResolve.c -o $(RESOLVE_O) $(OPTIONS)
	@ $(CCX64) -c $(COMMON)/MugenProtectSections.c -o $(COMMON)/MugenProtectSections.o $(OPTIONS)
	@ $(CCX64) -r $(ENTRY_O) $(MAPPER_O) $(UTIL_O) $(RESOLVE_O) $(COMMON)/MugenProtectSections.o -o $(EXECUTABLE_X64)

	@ echo "[*] Extract shellcode: $(RAWBINARY_X64)"
	@ python3 Scripts/extract.py -f $(EXECUTABLE_X64) -o $(RAWBINARY_X64)

	@ rm -f $(ENTRY_O) $(MAPPER_O) $(UTIL_O) $(RESOLVE_O) $(COMMON)/MugenProtectSections.o $(EXECUTABLE_X64)

clean:
	@ rm -rf Bin/*.o
	@ rm -rf Bin/*.bin
	@ rm -f Source/*.o $(COMMON)/*.o DllLdr.x64.o
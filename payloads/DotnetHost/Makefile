# Build DotnetHost.x64.dll on a Windows or mingw-w64 toolchain.
# Output: DotnetHost.x64.dll (copy next to this README for execute-assembly --fork)

DEMON   := ../Demon
CC      ?= x86_64-w64-mingw32-gcc
CFLAGS  := -Os -shared -DDOTNET_HOST -DDEBUG \
           -I$(DEMON)/include -I$(DEMON)/include/core \
           -fno-asynchronous-unwind-tables -masm=intel -fPIC \
           -Wno-incompatible-pointer-types \
           -Wl,--no-seh -s

CORE_SRC := $(DEMON)/src/core/Dotnet.c \
            $(DEMON)/src/core/Runtime.c \
            $(DEMON)/src/core/MiniStd.c

HOST_SRC := src/Entry.c src/HostBootstrap.c src/HostStubs.c src/HostLdr.c

.PHONY: all clean

all: DotnetHost.x64.dll

DotnetHost.x64.dll: $(HOST_SRC) $(CORE_SRC)
	$(CC) $(CFLAGS) -o $@ $(HOST_SRC) $(CORE_SRC) -lws2_32 -lwinhttp -ladvapi32 -lole32 -loleaut32 -mwindows

clean:
	rm -f DotnetHost.x64.dll
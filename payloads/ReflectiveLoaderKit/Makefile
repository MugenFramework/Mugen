# Convenience target: rebuild stage-0 + inject stubs and refresh ArtifactKit (see README.md).
ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/..)

.PHONY: all clean
all:
	$(MAKE) -C $(ROOT)/Shellcode x64 x86
	$(MAKE) -C $(ROOT)/DllLdr x64
	cp -f $(ROOT)/Shellcode.x64.bin $(ROOT)/ArtifactKit/default.x64.bin
	cp -f $(ROOT)/Shellcode.x86.bin $(ROOT)/ArtifactKit/default.x86.bin
	cp -f $(ROOT)/DllLdr.x64.bin $(ROOT)/ArtifactKit/mugen-inject.x64.bin

clean:
	$(MAKE) -C $(ROOT)/Shellcode clean
	$(MAKE) -C $(ROOT)/DllLdr clean
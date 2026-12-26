#ifndef DEMON_DOTNET_FORK_H
#define DEMON_DOTNET_FORK_H

/* Shared layout for reflective inject into sacrificial process (DotnetHost.dll). */
#pragma pack(push, 1)
typedef struct _DOTNET_FORK_PARAMS {
    WCHAR  PipeName[260];
    WCHAR  AppDomain[64];
    WCHAR  NetVersion[32];
    UINT32 AssemblySize;
    UINT32 ArgumentLength; /* bytes of wide-char argument string (incl. terminator) */
} DOTNET_FORK_PARAMS, *PDOTNET_FORK_PARAMS;
#pragma pack(pop)

BOOL DotnetExecuteFork(
    BUFFER PipeName,
    BUFFER AppDomain,
    BUFFER NetVersion,
    BUFFER Assembly,
    BUFFER Arguments,
    PVOID  HostDll,
    DWORD  HostDllSize,
    PVOID  DllLdr,
    DWORD  DllLdrSize
);

#endif
//go:build windows

// device-watch.go - Core Audio endpoint change notifications
//
// This file is part of the OpenSource GoDing project <https://github.com/HomeDing/goding>.
// Copyright (c) 2026-2026 by Matthias Hertel, <http://www.mathertel.de>
// This work is licensed under a BSD style license.
// See <https://github.com/HomeDing/goding/blob/main/LICENSE> for details.

package audio

import (
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/HomeDing/goding/internal/devicechange"
	win32 "github.com/deploymenttheory/go-bindings-win32/bindings/runtime/win32"
	w32audio "github.com/deploymenttheory/go-bindings-win32/bindings/win32/media/audio"
	"golang.org/x/sys/windows"
)

const (
	iidIUnknownData4_0 = 0xc0
	iidIUnknownData4_7 = 0x46
	comENoInterface    = uintptr(0x80004002)
	comEPointer        = uintptr(0x80004003)
	comVTableSlots     = 1024
)

var iidIUnknown = win32.GUID{Data4: [8]byte{iidIUnknownData4_0, 0, 0, 0, 0, 0, 0, iidIUnknownData4_7}}

type endpointNotificationClient struct {
	vtable *[comVTableSlots]uintptr
	refs   atomic.Uint32
}

var endpointNotificationVTable = [8]uintptr{
	syscall.NewCallback(endpointNotificationQueryInterface),
	syscall.NewCallback(endpointNotificationAddRef),
	syscall.NewCallback(endpointNotificationRelease),
	syscall.NewCallback(endpointNotificationDeviceStateChanged), // OnDeviceStateChanged
	syscall.NewCallback(endpointNotificationDeviceChanged),      // OnDeviceAdded
	syscall.NewCallback(endpointNotificationDeviceChanged),      // OnDeviceRemoved
	syscall.NewCallback(endpointNotificationDefaultChanged),     // OnDefaultDeviceChanged
	syscall.NewCallback(endpointNotificationPropertyChanged),    // OnPropertyValueChanged
}

// StartDeviceWatch registers a Core Audio endpoint notification client. The
// returned function stops the watcher and releases its COM resources.
func StartDeviceWatch() (func(), error) {
	stop := make(chan struct{})
	ready := make(chan error, 1)
	done := make(chan struct{})
	go watchAudioEndpoints(stop, ready, done)

	if err := <-ready; err != nil {
		<-done
		return nil, err
	}

	var stopOnce sync.Once
	return func() {
		stopOnce.Do(func() {
			close(stop)
			<-done
		})
	}, nil
}

func watchAudioEndpoints(stop <-chan struct{}, ready chan<- error, done chan<- struct{}) {
	defer close(done)
	enumerator, cleanupEnumerator, err := deviceEnumerator()
	if err != nil {
		ready <- fmt.Errorf("create audio device enumerator: %w", err)
		return
	}

	client, freeClient, err := newEndpointNotificationClient()
	if err != nil {
		cleanupEnumerator()
		ready <- err
		return
	}

	clientInterface := (*w32audio.IMMNotificationClient)(unsafe.Pointer(client))
	if err := enumerator.RegisterEndpointNotificationCallback(clientInterface); err != nil {
		freeClient()
		cleanupEnumerator()
		ready <- fmt.Errorf("register audio endpoint notifications: %w", err)
		return
	}

	slog.Info("registered Core Audio endpoint change notifications")
	ready <- nil
	<-stop

	if err := enumerator.UnregisterEndpointNotificationCallback(clientInterface); err != nil {
		slog.Warn("unregister Core Audio endpoint notifications failed", "error", err)
	}
	cleanupEnumerator()
	endpointNotificationRelease(uintptr(unsafe.Pointer(client)))
	runtime.KeepAlive(client)
	freeClient()
}

func newEndpointNotificationClient() (*endpointNotificationClient, func(), error) {
	size := uintptr(comVTableSlots) * unsafe.Sizeof(uintptr(0))
	address, err := windows.VirtualAlloc(0, size, windows.MEM_RESERVE|windows.MEM_COMMIT, windows.PAGE_READWRITE)
	if err != nil {
		return nil, nil, fmt.Errorf("allocate endpoint callback vtable: %w", err)
	}

	vtable := unsafe.Slice((*uintptr)(unsafe.Pointer(address)), comVTableSlots)
	copy(vtable, endpointNotificationVTable[:])

	client := &endpointNotificationClient{vtable: (*[comVTableSlots]uintptr)(unsafe.Pointer(address))}
	client.refs.Store(1)
	pinner := &runtime.Pinner{}
	pinner.Pin(client)

	free := func() {
		pinner.Unpin()
		if err := windows.VirtualFree(address, 0, windows.MEM_RELEASE); err != nil {
			slog.Warn("free endpoint callback vtable failed", "error", err)
		}
	}
	return client, free, nil
}

func endpointNotificationQueryInterface(this, riidAddress, resultAddress uintptr) uintptr {
	if riidAddress == 0 || resultAddress == 0 {
		return comEPointer
	}

	riid := *(*win32.GUID)(unsafe.Pointer(riidAddress))
	if riid != iidIUnknown && riid != w32audio.IID_IMMNotificationClient {
		*(*uintptr)(unsafe.Pointer(resultAddress)) = 0
		return comENoInterface
	}

	*(*uintptr)(unsafe.Pointer(resultAddress)) = this
	endpointNotificationAddRef(this)
	return 0
}

func endpointNotificationAddRef(this uintptr) uintptr {
	client := (*endpointNotificationClient)(unsafe.Pointer(this))
	return uintptr(client.refs.Add(1))
}

func endpointNotificationRelease(this uintptr) uintptr {
	client := (*endpointNotificationClient)(unsafe.Pointer(this))
	for {
		current := client.refs.Load()
		if current == 0 {
			return 0
		}
		if client.refs.CompareAndSwap(current, current-1) {
			return uintptr(current - 1)
		}
	}
}

func endpointNotificationDeviceStateChanged(_ uintptr, _ uintptr, _ uintptr) uintptr {
	devicechange.Notify()
	return 0
}

func endpointNotificationDeviceChanged(_ uintptr, _ uintptr) uintptr {
	devicechange.Notify()
	return 0
}

func endpointNotificationDefaultChanged(_ uintptr, _ uintptr, _ uintptr, _ uintptr) uintptr {
	devicechange.Notify()
	return 0
}

func endpointNotificationPropertyChanged(_ uintptr, _ uintptr, _ uintptr) uintptr {
	devicechange.Notify()
	return 0
}

// End.

package moviev1

import "testing"

func TestGeneratedMessages(t *testing.T) {
	request := &LoadMoviesRequest{From: 1, To: 2}
	if request.GetFrom() != 1 || request.GetTo() != 2 || request.String() == "" || request.ProtoReflect().Descriptor() == nil {
		t.Fatal("load request getters failed")
	}
	request.Reset()
	if request.GetFrom() != 0 || (*LoadMoviesRequest)(nil).GetTo() != 0 {
		t.Fatal("load request reset or nil getter failed")
	}

	movie := &Movie{Id: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"}
	movieError := &MovieError{Id: 2, Message: "not found"}
	response := &LoadMoviesResponse{Movies: []*Movie{movie}, Errors: []*MovieError{movieError}}
	if len(response.GetMovies()) != 1 || len(response.GetErrors()) != 1 || response.String() == "" || response.ProtoReflect().Descriptor() == nil {
		t.Fatal("load response getters failed")
	}
	if movie.GetId() != 1 || movie.GetTitle() == "" || movie.GetYear() != 1972 || movie.GetDirector() == "" || movie.String() == "" || movie.ProtoReflect().Descriptor() == nil {
		t.Fatal("movie getters failed")
	}
	if movieError.GetId() != 2 || movieError.GetMessage() == "" || movieError.String() == "" || movieError.ProtoReflect().Descriptor() == nil {
		t.Fatal("movie error getters failed")
	}
	lastRequest := &GetLastMovieRequest{}
	_ = lastRequest.String()
	if lastRequest.ProtoReflect().Descriptor() == nil {
		t.Fatal("last request methods failed")
	}

	response.Reset()
	movie.Reset()
	movieError.Reset()
	(&GetLastMovieRequest{}).Reset()
	if (*LoadMoviesResponse)(nil).GetMovies() != nil || (*LoadMoviesResponse)(nil).GetErrors() != nil ||
		(*Movie)(nil).GetId() != 0 || (*Movie)(nil).GetTitle() != "" || (*Movie)(nil).GetYear() != 0 || (*Movie)(nil).GetDirector() != "" ||
		(*MovieError)(nil).GetId() != 0 || (*MovieError)(nil).GetMessage() != "" {
		t.Fatal("nil getters failed")
	}

	if File_movie_v1_movie_proto == nil || MovieService_ServiceDesc.ServiceName == "" {
		t.Fatal("generated descriptors are unavailable")
	}
}
